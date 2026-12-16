package store

import (
	"context"
	"embed"
	"io/fs"

	"github.com/skudra-go/ant"
	"github.com/skudra-go/ant/dialect/postgres"
	"github.com/skudra-go/ant/dialect/sqlite"
	"github.com/skudra-go/ant/migrate"
)

//go:embed migrations
var migrationFiles embed.FS

func migrationConfig(engine string) (migrate.Config, error) {
	files, err := fs.Sub(migrationFiles, "migrations/"+engine)
	if err != nil {
		return migrate.Config{}, err
	}
	return migrate.Config{FS: files}, nil
}

// Use the same advisory lock key across server versions.
const migrationLock = 0x6461727473

func migrateSchema(ctx context.Context, db *database) error {
	engine := db.Dialect().Name()
	exists := "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type='table' AND name='bun_migrations')"
	if engine == "postgres" {
		exists = "SELECT to_regclass('bun_migrations') IS NOT NULL"
		unlock, err := advisoryLock(ctx, db, migrationLock)
		if err != nil {
			return err
		}
		defer unlock()
	}
	// Once started, finish recording the migrations even during server shutdown.
	ctx = context.WithoutCancel(ctx)
	cfg, err := migrationConfig(engine)
	if err != nil {
		return err
	}
	cfg.NoLock = true
	var legacy bool
	if err := db.DB().QueryRowContext(ctx, exists).Scan(&legacy); err != nil {
		return err
	}
	if legacy {
		versions, err := ant.Raw[string](db, "SELECT name FROM bun_migrations").All(ctx)
		if err != nil {
			return err
		}
		cfg.Skip = versions
	}
	return migrate.Up(ctx, db, cfg)
}

// MigrationCLI runs Ant's developer commands with the same models as the store.
// Run it from the repository root to use the writable migration directories.
func MigrationCLI(engine string) {
	d := sqlite.Dialect
	if engine == "postgres" {
		d = postgres.Dialect
	}
	migrate.Main[database](d, migrate.Config{
		Dir:        "internal/server/store/migrations",
		PerDialect: true,
	})
}
