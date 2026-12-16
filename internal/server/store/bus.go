package store

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// busChannel is the PostgreSQL channel the replicas of the server notify each other on.
const busChannel = "darts_o_mat"

const (
	busPing  = 15 * time.Second
	busRetry = time.Second
)

// Bus carries notifications between the replicas of the server with PostgreSQL's
// LISTEN/NOTIFY (service.Bus). The listener needs a session of its own, so it doesn't
// work through PgBouncer in transaction pooling.
type Bus struct {
	store *Store
}

// Bus returns the bus of a PostgreSQL database.
func (store *Store) Bus() *Bus {
	return &Bus{store: store}
}

// Publish sends the keys as one notification, separated by spaces. PostgreSQL delivers it
// once the statement is done, so the change has to be stored before.
func (b *Bus) Publish(ctx context.Context, keys ...string) error {
	_, err := databaseOf(b.store).DB().ExecContext(ctx, "SELECT pg_notify($1, $2)", busChannel, strings.Join(keys, " "))
	return err
}

// Listen receives the notifications until ctx is done. After the connection was lost it
// connects again and calls missed, as notifications may have been sent meanwhile; also
// once at the start, which is harmless.
func (b *Bus) Listen(ctx context.Context, receive func(keys []string), missed func()) {
	for ctx.Err() == nil {
		err := b.listen(ctx, receive, missed)
		if ctx.Err() != nil {
			return
		}
		log.Printf("listen for changes: %v", err)
		select {
		case <-ctx.Done():
		case <-time.After(busRetry):
		}
	}
}

// listen listens on one connection until it fails or ctx is done.
//
// Exec waits for LISTEN to take effect. Refresh subscribers after that point
// to cover changes made while this session was disconnected.
func (b *Bus) listen(ctx context.Context, receive func([]string), missed func()) error {
	conn, err := pgx.Connect(ctx, b.store.postgresDSN)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())
	if _, err := conn.Exec(ctx, "LISTEN "+busChannel); err != nil {
		return err
	}
	missed()
	for {
		wait, cancel := context.WithTimeout(ctx, busPing)
		msg, err := conn.WaitForNotification(wait)
		timedOut := wait.Err() == context.DeadlineExceeded
		cancel()
		if err != nil {
			if !timedOut {
				return err
			}
			// Probe a silent connection without broadcasting to every other replica.
			ping, stop := context.WithTimeout(ctx, busPing)
			err = conn.Ping(ping)
			stop()
			if err != nil {
				return err
			}
			continue
		}
		if msg.Payload != "" {
			receive(strings.Fields(msg.Payload))
		}
	}
}
