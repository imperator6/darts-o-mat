package store

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
	"github.com/skudra-go/ant"
)

// SiteStats counts the rows of each kind, the recent ones by their time, on both databases.
func TestSiteStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	testSiteStats(t, st)

	if os.Getenv(storetest.PostgresEnv) != "" {
		testSiteStats(t, newPostgresDatabase(t, "darts_o_mat_site_stats"))
	}
}

func testSiteStats(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	lastMonth := now.AddDate(0, 0, -site.RecentDays-1)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	anna, ben := createAccount(t, st, "anna"), createAccount(t, st, "ben")
	createAccount(t, st, "carl") // registered now, never active
	dora := createAccount(t, st, "dora")
	if _, err := st.db.Accounts.
		Where(ant.Eq(&accountCols.ID, anna.ID)).
		Update(ctx, ant.Set(&accountCols.LastSeenAt, &yesterday)); err != nil {
		t.Fatal(err)
	}
	_, err := ant.Raw[any](st.db, "UPDATE accounts SET last_seen_at = ?,created_at = ? WHERE id = ?", now.AddDate(0, 0, -10), lastMonth, ben.ID).Exec(ctx)
	check(err)
	if err := st.SetDisabled(ctx, dora.ID, true); err != nil {
		t.Fatal(err)
	}
	check(st.db.Players.Insert(ctx, &player.Player{Name: "guest", GuestOf: &anna.ID}))
	check(st.db.Players.Insert(ctx, &player.Player{Name: "deleted guest", GuestOf: &anna.ID, DeletedAt: &yesterday}))
	bot := player.Player{Name: "Bot", GuestOf: &anna.ID, Bot: true} // neither a guest nor its darts count
	check(st.db.Players.Insert(ctx, &bot))

	x01 := game.Settings{Mode: game.ModeX01}
	check(st.db.Games.Insert(ctx, &game.Game{Settings: x01}))                                                 // in the lobby
	check(st.db.Games.Insert(ctx, &game.Game{Settings: x01, StartedAt: &yesterday}))                          // running
	check(st.db.Games.Insert(ctx, &game.Game{Settings: x01, StartedAt: &yesterday, CompletedAt: &yesterday})) // completed lately
	check(st.db.Games.Insert(ctx, &game.Game{Settings: x01, StartedAt: &lastMonth, CompletedAt: &lastMonth}))
	check(st.db.Games.Insert(ctx, &game.Game{Settings: game.Settings{Mode: game.ModeCricket}, StartedAt: &yesterday, CompletedAt: &yesterday}))
	check(st.db.Games.Insert(ctx, &game.Game{Settings: x01, StartedAt: &yesterday, AbortedAt: &yesterday}))

	check(st.db.Tournaments.Insert(ctx, &tournament.Tournament{Format: tournament.Knockout, Settings: x01})) // in the lobby
	check(st.db.Tournaments.Insert(ctx, &tournament.Tournament{Format: tournament.Knockout, Settings: x01, StartedAt: &yesterday}))
	check(st.db.Tournaments.Insert(ctx, &tournament.Tournament{Format: tournament.Knockout, Settings: x01, StartedAt: &lastMonth, CompletedAt: &yesterday}))

	x, y := 1.0, 2.0
	check(st.db.Darts.Insert(ctx, &throw.Dart{GameID: 2, PlayerID: anna.PlayerID, Number: 20, Segment: 1, CreatedAt: yesterday}))
	check(st.db.Darts.Insert(ctx, &throw.Dart{GameID: 2, PlayerID: anna.PlayerID, Number: 20, Segment: 1, X: &x, Y: &y, CreatedAt: yesterday}))
	check(st.db.Darts.Insert(ctx, &throw.Dart{GameID: 2, PlayerID: anna.PlayerID, Takeout: true, CreatedAt: yesterday}))
	check(st.db.Darts.Insert(ctx, &throw.Dart{GameID: 2, PlayerID: bot.ID, Number: 20, Segment: 1, X: &x, Y: &y, CreatedAt: yesterday}))
	check(st.db.Darts.Insert(ctx, &throw.Dart{GameID: 4, PlayerID: anna.PlayerID, Number: 20, Segment: 1, X: &x, Y: &y, CreatedAt: lastMonth})) // a game started before

	boards := []board.Board{{AccountID: anna.ID, Name: "a", LastUsedAt: &yesterday}, {AccountID: anna.ID, Name: "b", LastUsedAt: &lastMonth}, {AccountID: ben.ID, Name: "c"}}
	for i := range boards {
		if err := st.CreateBoard(ctx, &boards[i]); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.SetBoardToken(ctx, boards[1].ID, "hash"); err != nil {
		t.Fatal(err)
	}

	got, err := st.SiteStats(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	want := site.Stats{
		Accounts:    site.AccountStats{Total: 4, Active: 1, ActiveRecent: 2, NewRecent: 3, Disabled: 1},
		Guests:      1,
		Games:       site.GameStats{Running: 1, Completed: 3, Aborted: 1, CompletedRecent: 2, CompletedByMode: map[game.Mode]int{game.ModeX01: 2, game.ModeCricket: 1}},
		Tournaments: site.TournamentStats{Running: 1, Completed: 1},
		Darts:       site.DartStats{Recent: 2, Camera: 1},
		Boards:      site.BoardStats{Total: 3, Camera: 1, UsedRecent: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}
