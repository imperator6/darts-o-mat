package store

import (
	"context"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/skudra-go/ant"
)

// SiteStats counts what the server holds for the admin page, one query per table. The
// recent numbers count from now back site.RecentDays days, Active site.ActiveDays.
func (store *Store) SiteStats(ctx context.Context, now time.Time) (site.Stats, error) {
	recent := now.AddDate(0, 0, -site.RecentDays)
	active := now.AddDate(0, 0, -site.ActiveDays)
	var s site.Stats

	var err error
	s.Accounts, err = one(ant.Raw[site.AccountStats](store.db, `SELECT COUNT(*) AS total,
		COUNT(CASE WHEN last_seen_at > ? THEN 1 END) AS active,
		COUNT(CASE WHEN last_seen_at > ? THEN 1 END) AS active_recent,
		COUNT(CASE WHEN created_at > ? THEN 1 END) AS new_recent,
		COUNT(CASE WHEN disabled THEN 1 END) AS disabled FROM accounts`, active, recent, recent).First(ctx))
	if err != nil {
		return s, err
	}
	f := playerCols
	guests, err := store.db.Players.
		Where(ant.IsNotNull(&f.GuestOf),
			ant.IsNull(&f.DeletedAt),
			ant.Eq(&f.Bot, false)).Count(ctx)
	if err != nil {
		return s, err
	}
	s.Guests = int(guests)
	const running = "COUNT(CASE WHEN started_at IS NOT NULL AND completed_at IS NULL AND aborted_at IS NULL THEN 1 END) AS running"
	s.Games, err = one(ant.Raw[site.GameStats](store.db, `SELECT `+running+`,
		COUNT(completed_at) AS completed, COUNT(aborted_at) AS aborted,
		COUNT(CASE WHEN completed_at > ? THEN 1 END) AS completed_recent FROM games`, recent).First(ctx))
	if err != nil {
		return s, err
	}
	type modeCount struct {
		Mode  game.Mode
		Games int
	}
	byMode, err := ant.Raw[modeCount](store.db, "SELECT mode,COUNT(*) AS games FROM games WHERE completed_at IS NOT NULL GROUP BY mode").All(ctx)
	if err != nil {
		return s, err
	}
	s.Games.CompletedByMode = map[game.Mode]int{}
	for _, m := range byMode {
		s.Games.CompletedByMode[m.Mode] = m.Games
	}
	s.Tournaments, err = one(ant.Raw[site.TournamentStats](store.db, "SELECT "+running+", COUNT(completed_at) AS completed FROM tournaments").First(ctx))
	if err != nil {
		return s, err
	}
	// Only recent games and human throws count towards camera use.
	s.Darts, err = one(ant.Raw[site.DartStats](store.db, `SELECT COUNT(*) AS recent, COUNT(d.x) AS camera
		FROM darts d JOIN games g ON g.id=d.game_id
		WHERE g.started_at > ? AND NOT d.takeout AND NOT d.leave AND NOT d.skip
		AND d.player_id NOT IN (SELECT id FROM players WHERE bot)`, recent).First(ctx))
	if err != nil {
		return s, err
	}
	s.Boards, err = one(ant.Raw[site.BoardStats](store.db, `SELECT COUNT(*) AS total,
		COUNT(CASE WHEN id IN (SELECT board_id FROM board_tokens) THEN 1 END) AS camera,
		COUNT(CASE WHEN last_used_at > ? THEN 1 END) AS used_recent FROM boards`, recent).First(ctx))
	return s, err
}
