package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/store"
)

// DecideBullOff settles a tie when bulling off: the players found playerID closer, so
// they start instead of throwing again. Without cameras the darts are only entered by
// field, e.g. both hit the bull.
func (s *Service) DecideBullOff(ctx context.Context, acc account.Account, gameID, playerID int64) (GameView, error) {
	return s.changeGame(ctx, "DecideBullOff", acc, gameID, func(g *game.Game, v GameView) error {
		if !slices.Contains(v.Common().BullOffTie, playerID) {
			return fmt.Errorf("%w: player %d isn't tied when bulling off", ErrInvalid, playerID)
		}
		g.BullOffCloser = &playerID
		return s.store.SetBullOffCloser(ctx, g)
	})
}

// AddDart registers the next dart of a game, for the player who is up, who has to be one
// of the account's and not a bot (ErrForbidden otherwise: nobody enters darts for another
// account's player, the cameras of a board do, see AddBoardDart; the server throws for a
// bot). The dart is only stored if the
// game accepts it; otherwise the error wraps dartboard.ErrInvalid or turn.ErrGameOver.
// A missing multiplier counts as single. Positions only come from the cameras
// (AddBoardDart), so a position given here is dropped.
func (s *Service) AddDart(ctx context.Context, acc account.Account, gameID int64, d throw.Dart) (GameView, error) {
	d.X, d.Y = nil, nil
	return s.changeGame(ctx, "AddDart", acc, gameID, func(g *game.Game, v GameView) error {
		if cur := v.Common().CurrentPlayerID; cur != nil && (!v.IsMine(*cur) || v.Game.IsBot(*cur)) {
			return ErrForbidden
		}
		if v.Common().WaitingForTakeout {
			return turn.ErrWaitingForTakeout // the replay would take the dart for the takeout
		}
		return s.storeDart(ctx, g, v, d)
	})
}

func (s *Service) storeDart(ctx context.Context, g *game.Game, v GameView, d throw.Dart) error {
	d.ID, d.GameID, d.CreatedAt = 0, g.ID, time.Time{} // the database sets the time
	normalizeDart(&d)
	if cur := v.Common().CurrentPlayerID; cur != nil {
		d.PlayerID = *cur // the replay below refuses the dart if the game is over
	}
	// The stored darts were accepted before, so an error can only come from the new
	// one, e.g. turn.ErrGameOver.
	if _, err := g.Play(append(v.Darts, d)); err != nil {
		return err
	}
	return s.store.AddDart(ctx, &d)
}

// UndoDart removes the last entry of the game's log, if the last dart is one of the
// account's players' (ErrForbidden otherwise). It may be a takeout: then the player
// waits for it again.
func (s *Service) UndoDart(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	return s.changeGame(ctx, "UndoDart", acc, gameID, func(g *game.Game, v GameView) error {
		if v.Completed {
			return ErrCompleted
		}
		if !v.MayUndo() {
			if len(v.Darts) == 0 {
				return ErrNothingToUndo
			}
			return ErrForbidden
		}
		err := s.store.DeleteLastDart(ctx, g.ID)
		if errors.Is(err, store.ErrNotFound) {
			return ErrNothingToUndo
		}
		return err
	})
}

// EditDart corrects what an earlier dart hit, e.g. when the cameras or a player got it
// wrong. Only the account of the player who threw it may (ErrForbidden otherwise). The
// whole game is replayed with the correction. It is refused if the game doesn't add up
// anymore (the replay's error), or if the correction ends a turn at a different dart,
// so that later darts would count for another player (ErrChangesThrowers).
func (s *Service) EditDart(ctx context.Context, acc account.Account, gameID, dartID int64, d throw.Dart) (GameView, error) {
	return s.changeGame(ctx, "EditDart", acc, gameID, func(g *game.Game, v GameView) error {
		if v.Completed {
			return ErrCompleted
		}
		darts := slices.Clone(v.Darts)
		i := slices.IndexFunc(darts, func(e throw.Dart) bool { return e.ID == dartID && e.IsDart() })
		if i < 0 {
			return ErrNotFound
		}
		if !v.MayEdit(i) {
			return ErrForbidden
		}
		normalizeDart(&d)
		d.ID, d.GameID, d.PlayerID = dartID, g.ID, darts[i].PlayerID
		darts[i] = d
		if _, err := g.Play(darts); errors.Is(err, turn.ErrWrongThrower) {
			return ErrChangesThrowers
		} else if err != nil {
			return err
		}
		return s.store.UpdateDart(ctx, &d)
	})
}

// normalizeDart completes a dart: a dart without a segment counts as a single (side
// unknown). Takeouts go through Takeout.
func normalizeDart(d *throw.Dart) {
	d.Takeout, d.Leave, d.Skip = false, false, false
	if d.Segment == dartboard.NoSegment {
		d.Segment = dartboard.Single
	}
}

// Takeout records that the darts were pulled out, so the next player throws. It only
// matters for games with a board (see game.Game.WaitsForTakeout) and only after darts
// were thrown in the current turn; otherwise nothing happens.
func (s *Service) Takeout(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	return s.changeGame(ctx, "Takeout", acc, gameID, func(g *game.Game, v GameView) error {
		return s.storeTakeout(ctx, g, v)
	})
}

func (s *Service) storeTakeout(ctx context.Context, g *game.Game, v GameView) error {
	if c := v.Common(); c.GameOver || (!c.WaitingForTakeout && c.DartsInTurn == 0) {
		return nil
	}
	return s.store.AddDart(ctx, &throw.Dart{GameID: g.ID, Takeout: true})
}
