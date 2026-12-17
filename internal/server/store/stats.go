package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/skudra-go/ant"
)

// AddResults stores the results of a completed game. A result that is stored already stays
// as it is, so storing a game twice (two requests at once) is harmless.
func (store *Store) AddResults(ctx context.Context, results []stats.Result) error {
	f := resultCols
	asRow := func(v *stats.Result) *resultRow {
		r := &resultRow{Result: *v}
		if v.TargetAttempts != nil {
			r.TargetAttempts = &ant.JSON[targets.KindCounts]{V: *v.TargetAttempts}
		}
		return r
	}
	conflict := ant.OnConflict(&f.GameID).And(ant.F(&f.PlayerID))
	return insertOnce(ctx, &databaseOf(store).Results, results, asRow, conflict)
}

// ListResults returns the stored results of the players.
func (store *Store) ListResults(ctx context.Context, playerIDs []int64) ([]stats.Result, error) {
	q := databaseOf(store).Results.Where(ant.In(&resultCols.PlayerID, playerIDs...)).OrderBy(&resultCols.GameID)
	return list(ctx, q)
}

// FillTargetAttempts adds the breakdown to old results without changing their totals.
func (store *Store) FillTargetAttempts(ctx context.Context, results []stats.Result) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		f := resultCols
		for _, r := range results {
			if r.TargetAttempts == nil {
				continue
			}
			counts := &ant.JSON[targets.KindCounts]{V: *r.TargetAttempts}
			_, err := tx.Results.Where(
				ant.Eq(&f.GameID, r.GameID), ant.Eq(&f.PlayerID, r.PlayerID), ant.IsNull(&f.TargetAttempts),
			).Update(ctx, ant.Set(&f.TargetAttempts, counts))
			if err != nil {
				return err
			}
		}
		return nil
	})
}

// ListRecentResults returns the stored results of the players in games of the mode and
// discipline, the most recent limit of them per player.
func (store *Store) ListRecentResults(ctx context.Context, playerIDs []int64, mode game.Mode, discipline game.Discipline, limit int) ([]stats.Result, error) {
	if len(playerIDs) == 0 {
		return []stats.Result{}, nil
	}
	rows, err := ant.Raw[resultRow](databaseOf(store), `SELECT * FROM (
		SELECT *, ROW_NUMBER() OVER (PARTITION BY player_id ORDER BY game_id DESC) AS n
		FROM game_stats WHERE player_id IN (?) AND mode = ? AND discipline = ?
		) ranked WHERE n <= ?`, playerIDs, mode, discipline, limit).All(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]stats.Result, len(rows))
	for i, r := range rows {
		results[i] = r.domain()
	}
	return results, nil
}

// ListPositions returns where the cameras saw the player's most recent darts, at most
// limit of them, of games of the discipline; with a mode only those of games of that mode
// (with all modes the discipline is the standard one of each). It finds them through the
// player's games (indexes game_players_player_id and darts_game_id), so it doesn't read
// all darts ever thrown, nor needs an index of its own on the largest table.
func (store *Store) ListPositions(ctx context.Context, playerID int64, mode game.Mode, discipline game.Discipline, limit int64) ([]dartboard.Point, error) {
	query := `SELECT d.x,d.y FROM darts d WHERE d.game_id IN (
		SELECT p.game_id FROM game_players p JOIN games g ON g.id=p.game_id
		WHERE p.player_id = ?`
	args := []any{playerID}
	if mode == stats.TargetTraining {
		query += " AND g.mode IN (?, ?)"
		args = append(args, game.ModeAroundTheClock, game.ModeSegmentTraining)
	} else {
		query += " AND g.discipline = ?"
		args = append(args, discipline)
		if mode != "" {
			query += " AND g.mode = ?"
			args = append(args, mode)
		}
	}
	query += `) AND d.player_id = ? AND d.x IS NOT NULL AND d.y IS NOT NULL ORDER BY d.id DESC LIMIT ?`
	return ant.Raw[dartboard.Point](databaseOf(store), query, append(args, playerID, limit)...).All(ctx)
}

// AddTournamentResults stores the results of a tournament that is over; stored ones stay.
func (store *Store) AddTournamentResults(ctx context.Context, results []stats.TournamentResult) error {
	f := tournamentResultCols
	asRow := func(v *stats.TournamentResult) *tournamentResultRow { return (*tournamentResultRow)(v) }
	conflict := ant.OnConflict(&f.TournamentID).And(ant.F(&f.PlayerID))
	return insertOnce(ctx, &databaseOf(store).TournamentResults, results, asRow, conflict)
}

// ListTournamentResults returns the stored tournament results of the players.
func (store *Store) ListTournamentResults(ctx context.Context, playerIDs []int64) ([]stats.TournamentResult, error) {
	return list(ctx, databaseOf(store).TournamentResults.Where(ant.In(&tournamentResultCols.PlayerID, playerIDs...)))
}

// AddQuits stores the games or tournaments players left; one that is stored already stays.
func (store *Store) AddQuits(ctx context.Context, quits []stats.Quit) error {
	f := quitCols
	asRow := func(v *stats.Quit) *quitRow { return (*quitRow)(v) }
	conflict := ant.OnConflict(&f.PlayerID).And(ant.F(&f.Tournament)).And(ant.F(&f.TargetID))
	return insertOnce(ctx, &databaseOf(store).Quits, quits, asRow, conflict)
}

// ListQuits returns the games and tournaments the players left.
func (store *Store) ListQuits(ctx context.Context, playerIDs []int64) ([]stats.Quit, error) {
	return list(ctx, databaseOf(store).Quits.Where(ant.In(&quitCols.PlayerID, playerIDs...)))
}

func insertOnce[R, T any](ctx context.Context, table *ant.Table[R], rows []T, asRow func(*T) *R, conflict *ant.Conflict) error {
	if len(rows) == 0 {
		return nil
	}
	batch := make([]*R, len(rows))
	for i := range rows {
		batch[i] = asRow(&rows[i])
	}
	_, err := table.InsertMany(ctx, batch, ant.WithConflict(conflict.DoNothing()))
	return err
}
