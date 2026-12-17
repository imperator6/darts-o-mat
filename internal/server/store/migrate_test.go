package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect"
	"github.com/skudra-go/ant/dialect/postgres"
	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"
	"github.com/skudra-go/ant/schema"
)

const clockTraining = "20261217000004"

func TestClockTrainingUpgrade(t *testing.T) {
	t.Parallel()
	for _, d := range []dialect.Dialect{sqlite.Dialect, postgres.Dialect} {
		t.Run(d.Name(), func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			dsn := t.TempDir() + "/clock.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
			if d.Name() == "postgres" {
				dsn = storetest.Postgres(t, "darts_o_mat_clock")
			}
			db, err := ant.Open[database](ctx, d, dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			cfg, err := migrationConfig(d.Name())
			if err != nil {
				t.Fatal(err)
			}
			cfg.Skip = []string{clockTraining}
			if err := migrate.Up(ctx, db, cfg); err != nil {
				t.Fatal(err)
			}
			st := &Store{db: db}
			create := func() game.Game {
				g := game.Game{Settings: game.Settings{Mode: game.ModeSegmentTraining, Rules: &segmenttraining.Settings{Double: true, Hits: 10}}.WithDefaults()}
				if err := st.CreateGame(ctx, &g); err != nil {
					t.Fatal(err)
				}
				return g
			}
			training := create()
			clock := create()
			result := stats.Result{GameID: clock.ID, PlayerID: 1, Mode: "around_the_clock", Hits: 20}
			if err := st.AddResults(ctx, []stats.Result{result}); err != nil {
				t.Fatal(err)
			}
			// The two tables assigned IDs independently.
			_, err = ant.Raw[any](db, `UPDATE games SET mode = 'around_the_clock', settings_id = ?, discipline = '' WHERE id = ?`, training.SettingsID, clock.ID).Exec(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, err = db.DB().ExecContext(ctx, `INSERT INTO game_settings_around_the_clock (id, bull, multiplier_skips) VALUES (1, false, true);
				INSERT INTO last_settings (account_id, mode, settings) VALUES (1, 'around_the_clock', '{"mode":"around_the_clock","rules":{"bull":false,"multiplier_skips":true}}')`)
			if err != nil {
				t.Fatal(err)
			}
			if err := migrateSchema(ctx, db); err != nil {
				t.Fatal(err)
			}
			got, err := st.GetGame(ctx, clock.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := segmenttraining.ClockSettings()
			want.Bull, want.MultiplierSkips = false, true
			if got.Discipline != game.TrainingClock || got.SettingsID == training.SettingsID || *got.Rules.(*segmenttraining.Settings) != want {
				t.Fatalf("migrated game: %+v", got)
			}
			results, err := st.ListRecentResults(ctx, []int64{1}, game.ModeSegmentTraining, game.TrainingClock, 1)
			if err != nil || len(results) != 1 || results[0].Hits != result.Hits {
				t.Fatalf("migrated results: %+v, %v", results, err)
			}
			last, ok, err := st.LastSettings(ctx, 1, game.ModeSegmentTraining)
			if err != nil || !ok || *last.Rules.(*segmenttraining.Settings) != want {
				t.Fatalf("last settings: %+v, %v", last, err)
			}
			create() // The next generated ID must still be free.
		})
	}
}

func TestSQLiteMigrationsMatchModels(t *testing.T) {
	t.Parallel()
	dsn := t.TempDir() + "/drift.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	st, err := NewSQLite(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	checkSchema(t, databaseOf(st), dsn)
}

func TestPostgresMigrationsMatchModels(t *testing.T) {
	t.Parallel()
	dsn := storetest.Postgres(t, "darts_o_mat_schema")
	st := openPostgres(t, dsn)
	checkSchema(t, databaseOf(st), dsn)
}

func checkSchema(t *testing.T, db *database, dsn string) {
	t.Helper()
	ctx := t.Context()
	d := db.Dialect()
	cfg, err := migrationConfig(d.Name())
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cfg.Out = &out
	cfg.DSN = dsn
	if err := migrate.Run[database](ctx, d, []string{"check"}, cfg); err != nil {
		t.Fatalf("check migrations: %v\n%s", err, &out)
	}

	// Drift compares the live schema with the snapshot, including the defaults
	// that still exist in SQL while Ant #372 prevents declaring them in Go.
	cfg.Source = driftSource{Source: migrate.FS(cfg.FS)}
	out.Reset()
	if err := migrate.Run[database](ctx, d, []string{"drift"}, cfg); err != nil {
		t.Fatalf("schema drift: %v\n%s", err, &out)
	}

	// Make one change of each kind and check that native drift reports all three.
	changeDefault := "ALTER TABLE site_settings ALTER COLUMN registration SET DEFAULT false"
	if d.Name() == "sqlite" {
		changeDefault = `
			ALTER TABLE site_settings RENAME TO previous_site_settings;
			CREATE TABLE site_settings (
				id INTEGER NOT NULL PRIMARY KEY,
				registration BOOLEAN NOT NULL DEFAULT false,
				captcha BOOLEAN NOT NULL DEFAULT true
			);
			INSERT INTO site_settings (id, registration, captcha)
				SELECT id, registration, captcha FROM previous_site_settings;
			DROP TABLE previous_site_settings;`
	}
	for _, query := range []string{
		"ALTER TABLE players ADD COLUMN unexpected_column TEXT",
		"DROP INDEX darts_game_id",
		changeDefault,
	} {
		if _, err := db.DB().ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	out.Reset()
	err = migrate.Run[database](ctx, d, []string{"drift"}, cfg)
	if !errors.Is(err, migrate.ErrDrift) {
		t.Fatalf("want schema drift, got %v\n%s", err, &out)
	}
	for _, want := range []string{"players.unexpected_column", "darts_game_id", "site_settings.registration"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("drift did not report %s:\n%s", want, &out)
		}
	}
}

type driftSource struct {
	migrate.Source
}

func (s driftSource) Snapshot(ctx context.Context) ([]byte, error) {
	data, err := s.Source.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	snapshot, err := schema.Decode(data)
	if err != nil {
		return nil, err
	}
	for _, table := range snapshot.Tables {
		switch table.Name {
		case "game_stats":
			table.Column("bots").Default = "false"
			fallthrough
		case "quits", "tournament_stats":
			table.Column("discipline").Default = "''"
		}
	}
	return snapshot.Encode()
}

func TestMigrationsIgnoreCancel(t *testing.T) {
	t.Parallel()
	pool, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pool.SetMaxOpenConns(1)
	db, err := ant.Wrap[database](sqlite.Dialect, pool)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := migrateSchema(ctx, db); err != nil {
		t.Fatal(err)
	}
	checkHistory(t, db)
}

func checkHistory(t *testing.T, db *database) {
	t.Helper()
	cfg, err := migrationConfig(db.Dialect().Name())
	if err != nil {
		t.Fatal(err)
	}
	entries, err := migrate.Status(t.Context(), db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("empty migration history")
	}
	for _, entry := range entries {
		if entry.State != migrate.Done {
			t.Errorf("migration %s: %s", entry.ID, entry.State)
		}
	}
}

func TestPostgresMigrationsConcurrently(t *testing.T) {
	t.Parallel()
	dsn := storetest.Postgres(t, "darts_o_mat_migrate_concurrently")
	const replicas = 4
	errs := make(chan error, replicas)
	for range replicas {
		go func() {
			st, err := NewPostgres(t.Context(), dsn)
			if err == nil {
				err = st.Close()
			}
			errs <- err
		}()
	}
	for range replicas {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	checkHistory(t, databaseOf(openPostgres(t, dsn)))
}

// An older installation already has the initial schema and a real account.
// The next migration adds the admin flag and makes that account the first admin.
func TestUpgradeFromBun(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			driver, dsn := "sqlite", t.TempDir()+"/old.db"
			open := NewSQLite
			if engine == "postgres" {
				driver, dsn = "pgx", storetest.Postgres(t, "darts_o_mat_upgrade")
				open = NewPostgres
			}
			pool, err := sql.Open(driver, dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			initial, err := migrationFiles.ReadFile("migrations/" + engine + "/versions/20261022000000_initial.up.sql")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := pool.ExecContext(ctx, string(initial)); err != nil {
				t.Fatal(err)
			}
			_, err = pool.ExecContext(ctx, `CREATE TABLE bun_migrations (name VARCHAR NOT NULL);
		INSERT INTO bun_migrations VALUES ('20261022000000');
		INSERT INTO players (name) VALUES ('Alice');
		INSERT INTO accounts (username,password_hash,player_id) VALUES ('alice','hash',1);`)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				st, err := open(ctx, dsn)
				if err != nil {
					t.Fatal(err)
				}
				a, err := st.GetAccountByUsername(ctx, "alice")
				st.Close()
				if err != nil || !a.Admin || a.PlayerID != 1 || a.PasswordHash != "hash" {
					t.Fatalf("account after upgrade: %+v, %v", a, err)
				}
			}
			var reapplied int
			if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM ant_migrations WHERE version='20261022000000'").Scan(&reapplied); err != nil {
				t.Fatal(err)
			}
			if reapplied != 0 {
				t.Fatal("initial migration ran again")
			}
		})
	}
}

func TestAntColumnTypesUpgrade(t *testing.T) {
	t.Parallel()
	for _, d := range []dialect.Dialect{sqlite.Dialect, postgres.Dialect} {
		for _, history := range []string{"ant", "bun"} {
			t.Run(d.Name()+"/"+history, func(t *testing.T) {
				t.Parallel()
				testAntColumnTypesUpgrade(t, d, history)
			})
		}
	}
}

func testAntColumnTypesUpgrade(t *testing.T, d dialect.Dialect, history string) {
	t.Helper()
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	dsn := t.TempDir() + "/old.db?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	open := NewSQLite
	if d.Name() == "postgres" {
		dsn = storetest.Postgres(t, "darts_o_mat_ant_types_"+history)
		open = NewPostgres
	}
	db, err := ant.Open[database](ctx, d, dsn)
	check(err)
	t.Cleanup(func() { db.Close() })
	const columnTypes = "20261215000000"
	const fillStats = "20261216000000"
	const fillColorsAndNumbers = "20261216000001"
	const segmentTraining = "20261216000002"
	const trainingDisciplines = "20261217000000"
	const finishSequence = "20261217000001"
	const targetAttempts = "20261217000002"
	const trainingShanghai = "20261217000003"
	cfg, err := migrationConfig(d.Name())
	check(err)
	versions := []string{columnTypes, fillStats, fillColorsAndNumbers, segmentTraining, trainingDisciplines, finishSequence, targetAttempts, trainingShanghai, clockTraining}
	cfg.Skip = versions
	check(migrate.Up(ctx, db, cfg))
	old := &Store{db: db}
	alice := createAccount(t, old, "alice")
	deleted := createAccount(t, old, "deleted")
	_, err = ant.Raw[any](db, "UPDATE players SET color = NULL WHERE id = ?", alice.PlayerID).Exec(ctx)
	check(err)
	check(old.SetPlayerColor(ctx, deleted.PlayerID, "red"))
	_, err = ant.Raw[any](db, "DELETE FROM accounts WHERE id = ?", deleted.ID).Exec(ctx)
	check(err)
	g := game.Game{Settings: game.Settings{
		Mode: game.ModeX01, Legs: 1, Sets: 1, RoundLimit: 100,
		Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble},
	}}
	check(old.CreateGame(ctx, &g))
	x, y := 12.25, -3.125
	dart := throw.Dart{GameID: g.ID, PlayerID: alice.PlayerID, X: &x, Y: &y}
	check(old.AddDart(ctx, &dart))
	_, err = ant.Raw[any](db, "UPDATE darts SET number = NULL WHERE id = ?", dart.ID).Exec(ctx)
	check(err)
	check(old.AddDart(ctx, &throw.Dart{GameID: g.ID, PlayerID: alice.PlayerID, Number: 20}))
	const duration = 1234567890 * time.Nanosecond
	// Use the original on-disk units and leave leg_time NULL.
	_, err = ant.Raw[any](db, `INSERT INTO game_stats (game_id, player_id, mode, won, game_time, points)
		VALUES (?, ?, ?, ?, ?, ?)`, g.ID, alice.PlayerID, g.Mode, true, int64(duration), 501).Exec(ctx)
	check(err)
	if history == "bun" {
		_, err := db.DB().ExecContext(ctx, `CREATE TABLE bun_migrations (name VARCHAR NOT NULL);
			INSERT INTO bun_migrations (name) SELECT version FROM ant_migrations;
			DROP TABLE ant_migrations;`)
		check(err)
	} else {
		// Ant installations may already have the types and statistics migrations recorded.
		cfg.Skip = versions[2:] // Apply only columnTypes and fillStats.
		check(migrate.Up(ctx, db, cfg))
	}
	check(old.Close())

	st, err := open(ctx, dsn)
	check(err)
	defer st.Close()
	// The production startup path must be safe to repeat and record the conversion once.
	check(migrateSchema(ctx, databaseOf(st)))
	for _, version := range versions {
		applied, err := ant.Raw[int](st.db, "SELECT COUNT(*) FROM ant_migrations WHERE version = ?", version).First(ctx)
		check(err)
		if *applied != 1 {
			t.Fatalf("migration %s recorded %d times", version, *applied)
		}
	}
	a, err := st.GetAccount(ctx, alice.ID)
	check(err)
	if a.Username != alice.Username || !a.CreatedAt.Equal(alice.CreatedAt) || !a.Admin {
		t.Fatalf("account after conversion: %+v", a)
	}
	got, err := st.GetGame(ctx, g.ID)
	check(err)
	if rules, ok := got.Rules.(*x01.Settings); !ok || rules.StartScore != 501 || rules.OutMode != x01.OutModeDouble {
		t.Fatalf("X01 settings after conversion: %+v", got.Rules)
	}
	darts, err := st.ListDarts(ctx, g.ID)
	check(err)
	if len(darts) != 2 || darts[0].Number != 0 || darts[1].Number != 20 || darts[0].X == nil || darts[0].Y == nil || *darts[0].X != x || *darts[0].Y != y {
		t.Fatalf("dart positions after conversion: %+v", darts)
	}
	players, err := st.GetPlayers(ctx, []int64{alice.PlayerID, deleted.PlayerID})
	check(err)
	if len(players) != 2 || players[0].Color != "" || players[1].Color != "red" {
		t.Fatalf("player colors after conversion: %+v", players)
	}
	results, err := st.ListResults(ctx, []int64{alice.PlayerID})
	check(err)
	wantDuration := duration
	if d.Name() == "postgres" {
		wantDuration = duration.Truncate(time.Microsecond)
	}
	if len(results) != 1 || results[0].Points != 501 || results[0].GameTime != wantDuration {
		t.Fatalf("results after conversion: %+v, want 501 points and %s", results, wantDuration)
	}
	recent, err := st.ListRecentResults(ctx, []int64{alice.PlayerID}, g.Mode, game.StandardDiscipline, 1)
	check(err)
	if !slices.Equal(results, recent) {
		t.Fatalf("recent results after conversion: %+v, want %+v", recent, results)
	}
	if results[0].LegTime != 0 || results[0].Marks != 0 {
		t.Fatalf("missing duration and marks should become zero: %+v", results[0])
	}
	if next := createAccount(t, st, "next"); next.ID <= deleted.ID {
		t.Fatalf("account ID %d reused a deleted ID", next.ID)
	}
}
