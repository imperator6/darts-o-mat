package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/skudra-go/ant"
)

// SetRating stores the thumb a player gave another in a game, replacing an earlier one.
func (store *Store) SetRating(ctx context.Context, r player.Rating) error {
	f := ratingCols
	conflict := ant.OnConflict(&f.GameID).And(ant.F(&f.RaterID)).And(ant.F(&f.RatedID))
	_, err := databaseOf(store).Ratings.Upsert(ctx, (*ratingRow)(&r), conflict.DoUpdate(ant.F(&f.Up)))
	return err
}

// ListRatingsBy returns the thumbs the player gave in a game.
func (store *Store) ListRatingsBy(ctx context.Context, gameID, raterID int64) ([]player.Rating, error) {
	return list(ctx, databaseOf(store).Ratings.Where(ant.Eq(&ratingCols.GameID, gameID), ant.Eq(&ratingCols.RaterID, raterID)))
}

// Reputations returns the thumbs the players got, by player; players without any aren't in it.
// Every player counts once for each other: only the thumb they gave in the newest game (the
// highest ID) counts, so playing many games against one friend doesn't add up.
func (store *Store) Reputations(ctx context.Context, playerIDs []int64) (map[int64]player.Reputation, error) {
	reputations := map[int64]player.Reputation{}
	if len(playerIDs) == 0 {
		return reputations, nil
	}
	type count struct {
		RatedID int64
		Up      bool
		N       int
	}
	rows, err := ant.Raw[count](store.db, `SELECT rated_id, up, COUNT(*) AS n FROM ratings AS rating
		WHERE rated_id IN (?) AND game_id = (SELECT MAX(r2.game_id) FROM ratings AS r2
		WHERE r2.rater_id = rating.rater_id AND r2.rated_id = rating.rated_id)
		GROUP BY rated_id, up`, playerIDs).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		r := reputations[row.RatedID]
		if row.Up {
			r.Up = row.N
		} else {
			r.Down = row.N
		}
		reputations[row.RatedID] = r
	}
	return reputations, nil
}
