package store

import (
	"context"
	"time"

	"github.com/skudra-go/ant"
)

// loginFailure is a failed login, by the key it counts for (a username or a network, the
// service tells them apart).
type loginFailure struct {
	Key      string
	FailedAt time.Time
}

func (loginFailure) Configure(b *ant.ModelBuilder[loginFailure]) {
	b.Table("login_failures")
	b.NoKey()
	f := ant.Fields[loginFailure]()
	b.Index(&f.Key).And(&f.FailedAt).Name("login_failures_key_failed_at")
}

// CountLoginFailures returns how many failed logins the key had after since.
func (store *Store) CountLoginFailures(ctx context.Context, key string, since time.Time) (int, error) {
	n, err := databaseOf(store).LoginFailures.Where(ant.Eq(&loginFailureCols.Key, key),
		ant.Gt(&loginFailureCols.FailedAt, since)).Count(ctx)
	return int(n), err
}

// AddLoginFailure stores a failed login of the key at the time, and forgets the failures
// of all keys that are older than forget.
func (store *Store) AddLoginFailure(ctx context.Context, key string, at, forget time.Time) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.LoginFailures.Where(ant.Lte(&loginFailureCols.FailedAt, forget)).Delete(ctx); err != nil {
			return err
		}
		return tx.LoginFailures.Insert(ctx, &loginFailure{Key: key, FailedAt: at})
	})
}

// ResetLoginFailures forgets the failed logins of the key.
func (store *Store) ResetLoginFailures(ctx context.Context, key string) error {
	_, err := databaseOf(store).LoginFailures.Where(ant.Eq(&loginFailureCols.Key, key)).Delete(ctx)
	return err
}
