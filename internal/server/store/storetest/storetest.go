// Package storetest makes PostgreSQL databases for the tests of the store and of the
// service.
package storetest

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// PostgresEnv names the variable with the data source name of a PostgreSQL database the
// tests may empty, e.g. postgres://postgres:test@localhost:5432/postgres?sslmode=disable
// for a server from
//
//	docker run --rm -e POSTGRES_PASSWORD=test -p 5432:5432 postgres
//
// Without it the tests that need PostgreSQL are skipped.
const PostgresEnv = "DARTS_O_MAT_TEST_POSTGRES"

// Postgres makes an empty database with the name on the server of PostgresEnv and returns
// its data source name. It skips the test if PostgresEnv isn't set.
//
// A database left by an earlier run is emptied rather than dropped: DROP DATABASE waits for
// a checkpoint, which after a run can take longer than the test timeout on a
// slow disk, and the tests that make databases wait for one another's.
func Postgres(t *testing.T, name string) string {
	t.Helper()
	dsn := os.Getenv(PostgresEnv)
	if dsn == "" {
		t.Skip(PostgresEnv + " isn't set")
	}
	ctx := context.Background()
	server, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	var exists bool
	if err := server.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		if _, err := server.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
			t.Fatal(err)
		}
	}

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	databaseDSN := u.String()
	database, err := sql.Open("pgx", databaseDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	if _, err := database.ExecContext(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	return databaseDSN
}
