package store

import (
	"context"
	"errors"
	"time"

	"github.com/skudra-go/ant"
)

// serverStart is when a server last started, one row (ID 1) for all replicas.
type serverStart struct {
	ID        int64
	StartedAt time.Time
}

func (serverStart) Configure(b *ant.ModelBuilder[serverStart]) {
	b.Table("server_start")
	b.Key(&ant.Fields[serverStart]().ID).NotGenerated()
}

// SetStarted stores that a server started at t.
func (store *Store) SetStarted(ctx context.Context, t time.Time) error {
	f := serverStartCols
	_, err := databaseOf(store).ServerStarts.Upsert(ctx, &serverStart{ID: 1, StartedAt: t}, ant.OnConflict(&f.ID).DoUpdate(ant.F(&f.StartedAt)))
	return err
}

// Started returns when a server last started, the zero time if none did yet.
func (store *Store) Started(ctx context.Context) (time.Time, error) {
	s, err := databaseOf(store).ServerStarts.Find(ctx, int64(1))
	if errors.Is(err, ant.ErrNotFound) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return s.StartedAt, nil
}
