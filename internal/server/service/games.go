package service

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
)

// Game returns the view of one game for the account, with its rematch: for the game's page
// and as the answer to a change.
func (s *Service) Game(ctx context.Context, acc account.Account, id int64) (GameView, error) {
	g, err := s.store.GetGame(ctx, id)
	if err != nil {
		return GameView{}, err
	}
	return s.viewWithRematch(ctx, acc, g)
}

// loadView is Game without the rematch, for the checks before a change under the lock,
// which don't need it.
func (s *Service) loadView(ctx context.Context, acc account.Account, id int64) (GameView, error) {
	g, err := s.store.GetGame(ctx, id)
	if err != nil {
		return GameView{}, err
	}
	return s.view(ctx, acc, g)
}

// ListGames returns the most recent games with a player of the account, newest first.
func (s *Service) ListGames(ctx context.Context, acc account.Account, limit int) ([]GameView, error) {
	games, err := s.store.ListGames(ctx, acc.ID, acc.PlayerID, limit)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, acc, games)
}

// abortGame marks the game as aborted and tells its subscribers. The caller holds the lock (s.lock).
func (s *Service) abortGame(ctx context.Context, g *game.Game) error {
	now := s.now()
	g.AbortedAt = &now
	if err := s.store.AbortGame(ctx, g); err != nil {
		return err
	}
	s.notifyGame(*g)
	return nil
}

// changeGame applies change to a game the account may throw in and tells the game's
// subscribers. Changes are applied one at a time, so change sees the current darts in
// v and two darts can't both pass the replay check against the same state. The name
// of the operation goes into the log when it holds the lock long.
func (s *Service) changeGame(ctx context.Context, name string, acc account.Account, gameID int64, change func(g *game.Game, v GameView) error) (GameView, error) {
	g, err := s.changeLocked(ctx, name, func() (GameView, error) {
		return s.throwableGame(ctx, acc, gameID)
	}, change)
	if err != nil {
		return GameView{}, err
	}
	return s.viewWithRematch(ctx, acc, g)
}

// changeByCameras is changeGame for what a board's cameras report, in the running game
// on the board (ErrNoActiveGame without one), found under the lock. It isn't done by an
// account, so there are no rights to check and the view has nothing of a viewer. It
// returns the game's id: that is all darts-o-cam reads of the answer, so no view is built
// for it.
func (s *Service) changeByCameras(ctx context.Context, name string, b board.Board, change func(g *game.Game, v GameView) error) (int64, error) {
	g, err := s.changeLocked(ctx, name, func() (GameView, error) {
		return s.activeGame(ctx, b)
	}, change)
	if err != nil {
		return 0, err
	}
	return g.ID, nil
}

// changeLocked loads the game's view, applies change to it and tells the game's
// subscribers, all under the lock. The caller builds its answer after the lock: it may
// then show a later change of someone else as well, which is only newer, and every
// change waits for the lock no longer than needed (with SQLite's one connection the
// views would wait for the pages that render the change at the same time).
func (s *Service) changeLocked(ctx context.Context, name string, load func() (GameView, error), change func(g *game.Game, v GameView) error) (game.Game, error) {
	unlock, err := s.lock(ctx, name)
	if err != nil {
		return game.Game{}, err
	}
	defer unlock()
	v, err := load()
	if err != nil {
		return game.Game{}, err
	}
	g := v.Game
	if err := change(&g, v); err != nil {
		return game.Game{}, err
	}
	s.notifyGame(g)
	return g, nil
}

// throwableGame returns the view of the game if the account may enter darts right now.
// The caller holds the lock (s.lock).
func (s *Service) throwableGame(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	v, err := s.loadView(ctx, acc, gameID)
	if err != nil {
		return GameView{}, err
	}
	if v.Game.Aborted() {
		return GameView{}, ErrAborted
	}
	if !v.CanThrow {
		return GameView{}, ErrForbidden
	}
	if !v.Started {
		return GameView{}, ErrNotReady
	}
	return v, nil
}
