package store

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/store/storetest"
	"github.com/skudra-go/ant"
)

// The unique index keeps an email to one account even when the check before it is skipped,
// as when two requests race, and lets any number of accounts have none.
func TestEmailIndex(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() }) // the in-memory database is gone with it, also for -count
	insert := func(username, email string) error {
		a := account.Account{Username: username, Email: email, PasswordHash: "x", PlayerID: int64(len(username))}
		return databaseOf(st).Accounts.Insert(ctx, (*accountRow)(&a))
	}
	if err := insert("aaa", ""); err != nil {
		t.Fatal(err)
	}
	if err := insert("bbbb", ""); err != nil {
		t.Errorf("a second account without an email: %v", err)
	}
	if err := insert("ccccc", "c@example.com"); err != nil {
		t.Fatal(err)
	}
	if err := insert("dddddd", "c@example.com"); err == nil {
		t.Error("two accounts with the same email were stored")
	}
}

// The store keeps the last admin by itself, also when the service's check before it is
// skipped: neither taking the role nor deleting the account goes through.
func TestKeepLastAdmin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	anna, ben := createAccount(t, st, "anna"), createAccount(t, st, "ben") // anna is the admin

	if err := st.SetAdmin(ctx, anna.ID, false); !errors.Is(err, account.ErrLastAdmin) {
		t.Errorf("taking the role from the last admin: %v, want account.ErrLastAdmin", err)
	}
	if err := st.DeleteAccount(ctx, anna); !errors.Is(err, account.ErrLastAdmin) {
		t.Errorf("deleting the last admin: %v, want account.ErrLastAdmin", err)
	}
	if err := st.SetAdmin(ctx, ben.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := st.SetAdmin(ctx, anna.ID, false); err != nil {
		t.Errorf("taking the role from one of two admins: %v", err)
	}
	if err := st.DeleteAccount(ctx, ben); !errors.Is(err, account.ErrLastAdmin) {
		t.Errorf("deleting ben, now the last admin: %v, want account.ErrLastAdmin", err)
	}
	if err := st.DeleteAccount(ctx, anna); err != nil {
		t.Errorf("deleting an account that isn't an admin: %v", err)
	}
}

// On PostgreSQL two transactions that each take the role from one of the last two admins
// don't both go through: the second waits for the first one's lock and then sees that its
// admin is the only one left. Needs DARTS_O_MAT_TEST_POSTGRES like
// TestPostgresMigrationsMatchModels, but uses a database of its own, since that test
// empties the schema.
func TestKeepLastAdminPostgres(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := newPostgresDatabase(t, "darts_o_mat_keep_last_admin")
	anna, ben := createAccount(t, st, "anna"), createAccount(t, st, "ben")
	if err := st.SetAdmin(ctx, ben.ID, true); err != nil {
		t.Fatal(err)
	}

	// The first transaction takes the role from anna and holds on.
	tx, err := ant.Begin(ctx, databaseOf(st))
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := keepAdmin(ctx, tx, anna.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Accounts.
		Where(ant.Eq(&accountCols.ID, anna.ID)).
		Update(ctx, ant.Set(&accountCols.Admin, false)); err != nil {
		t.Fatal(err)
	}

	// The second takes it from ben meanwhile: it has to wait.
	done := make(chan error, 1)
	go func() { done <- st.SetAdmin(ctx, ben.ID, false) }()
	select {
	case err := <-done:
		t.Fatalf("taking the role from ben didn't wait for the first transaction: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, account.ErrLastAdmin) {
		t.Errorf("taking the role from ben after anna's: %v, want account.ErrLastAdmin", err)
	}
}

// A new session deletes the expired ones of all accounts and keeps the others.
func TestCreateSessionDeletesExpired(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st, err := NewSQLite(ctx, "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	anna, ben := createAccount(t, st, "anna"), createAccount(t, st, "ben")
	now := time.Now()
	sessions := []account.Session{
		{TokenHash: "expired", AccountID: ben.ID, ExpiresAt: now.Add(-time.Hour)},
		{TokenHash: "valid", AccountID: ben.ID, ExpiresAt: now.Add(time.Hour)},
	}
	if err := databaseOf(st).Sessions.Insert(ctx, (*sessionRow)(&sessions[0]), (*sessionRow)(&sessions[1])); err != nil {
		t.Fatal(err)
	}

	if err := st.CreateSession(ctx, &account.Session{TokenHash: "new", AccountID: anna.ID, ExpiresAt: now.Add(time.Hour)}, now); err != nil {
		t.Fatal(err)
	}

	left, err := ant.Pluck(ctx, databaseOf(st).Sessions.Query().OrderBy(&sessionCols.TokenHash), &sessionCols.TokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(left, " "), "new valid"; got != want {
		t.Errorf("sessions after the login: %s, want %s", got, want)
	}
}

// createAccount stores an account with its player; the first one is the admin.
func createAccount(t *testing.T, st *Store, username string) account.Account {
	t.Helper()
	a := account.Account{Username: username, PasswordHash: "x"}
	if err := st.CreateAccount(context.Background(), &a, &player.Player{Name: username}); err != nil {
		t.Fatal(err)
	}
	return a
}

// newPostgresDatabase makes an empty database with the name (storetest.Postgres) and opens
// the store on it.
func newPostgresDatabase(t *testing.T, name string) *Store {
	t.Helper()
	return openPostgres(t, storetest.Postgres(t, name))
}

// A failed account insert rolls back the player inserted in the same transaction.
func TestCreateAccountRollback(t *testing.T) {
	t.Parallel()
	for _, engine := range []string{"sqlite", "postgres"} {
		t.Run(engine, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			var st *Store
			if engine == "postgres" {
				st = newPostgresDatabase(t, "darts_o_mat_rollback")
			} else {
				var err error
				st, err = NewSQLite(ctx, ":memory:")
				if err != nil {
					t.Fatal(err)
				}
				defer st.Close()
			}
			first := createAccount(t, st, "anna")
			duplicate := account.Account{ID: first.ID, Username: "ben", PasswordHash: "x"}
			if err := st.CreateAccount(ctx, &duplicate, &player.Player{Name: "Ben"}); err == nil {
				t.Fatal("duplicate account ID accepted")
			}
			if duplicate.PlayerID == 0 {
				t.Fatal("failed before inserting the player")
			}
			players, err := st.GetPlayers(ctx, []int64{first.PlayerID, duplicate.PlayerID})
			if err != nil {
				t.Fatal(err)
			}
			if len(players) != 1 || players[0].ID != first.PlayerID {
				t.Fatalf("players after rollback: %+v", players)
			}
		})
	}
}
