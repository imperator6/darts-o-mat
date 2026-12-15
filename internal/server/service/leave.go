package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

// ErrCantLeave means the player can't leave the game, e.g. they aren't in it anymore.
var ErrCantLeave = turn.ErrCantLeave

// LeaveGame lets an account leave a game with all its players, itself and its guests. All
// participants are equal, nobody has to end a game for the others (user's decision
// 2026-10-18; there is no "abort"):
//
//   - In the lobby the players are simply removed, which frees the seats of an open game.
//     The returned view is empty then, the game isn't theirs anymore.
//   - In a running game the others play on without them (a log entry throw.Dart.Leave per
//     player, the legs and sets they won stay theirs), unless fewer than two players
//     (one in a game without a winner, see game.Mode.NoWinner) would be left, or only bots:
//     then the game is aborted. A game of one account alone is aborted by leaving it, which
//     is what "Abort game" means there.
//   - Leaving a game of a tournament leaves the tournament, see LeaveTournament.
//
// While bulling off, who leaves is out of it (see turn.Turn.Leave).
func (s *Service) LeaveGame(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	unlock, err := s.lock(ctx, "LeaveGame")
	if err != nil {
		return GameView{}, err
	}
	defer unlock()
	v, err := s.loadView(ctx, acc, gameID)
	if err != nil {
		return GameView{}, err
	}
	switch {
	case v.Invited:
		return GameView{}, ErrForbidden // decline the invitation instead
	case v.Game.Aborted():
		return GameView{}, ErrAborted
	case v.Common().GameOver:
		return GameView{}, turn.ErrGameOver
	case v.HasLeft:
		return GameView{}, fmt.Errorf("%w: you left the game already", ErrInvalid)
	}
	if v.Game.TournamentID != nil {
		tv, err := s.Tournament(ctx, acc, *v.Game.TournamentID)
		if err != nil {
			return GameView{}, err
		}
		if err := s.leaveTournament(ctx, tv, true); err != nil {
			return GameView{}, err
		}
		return s.Game(ctx, acc, gameID)
	}
	return s.leave(ctx, acc, v)
}

// leave is LeaveGame after the checks. The caller holds the lock (s.lock).
func (s *Service) leave(ctx context.Context, acc account.Account, v GameView) (GameView, error) {
	gameID := v.Game.ID
	if !v.Started { // still in the lobby
		l, err := s.loadLobby(ctx, GameLobby(gameID))
		if err != nil {
			return GameView{}, err
		}
		for _, id := range v.Mine {
			if err := s.removeSeat(ctx, l, id); err != nil {
				return GameView{}, err
			}
		}
		return GameView{}, nil
	}

	entries := v.leaveEntries()
	// Leaving a game against bots isn't leaving people, and a game without a winner can't be
	// given up: neither counts as left early.
	var quits []int64
	if !v.Game.HasBots() && !v.Game.Mode.NoWinner() {
		for _, e := range entries {
			quits = append(quits, e.PlayerID)
		}
	}
	switch abort, err := tooFewLeft(v.Game, append(slices.Clip(v.Darts), entries...)); {
	case abort:
		if err := s.abortGame(ctx, &v.Game); err != nil {
			return GameView{}, err
		}
		if err := s.recordQuits(ctx, v.Game.Settings, false, gameID, quits); err != nil {
			return GameView{}, err
		}
		return s.viewWithRematch(ctx, acc, v.Game)
	case errors.Is(err, turn.ErrCantLeave):
		return GameView{}, err
	case err != nil:
		return GameView{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	for i := range entries {
		if err := s.store.AddDart(ctx, &entries[i]); err != nil {
			return GameView{}, err
		}
	}
	if err := s.recordQuits(ctx, v.Game.Settings, false, gameID, quits); err != nil {
		return GameView{}, err
	}
	s.notifyGame(v.Game)
	return s.viewWithRematch(ctx, acc, v.Game)
}

// leaveEntries returns the log entries of LeaveGame in a running game: one for each of the
// viewer's players still in it.
func (v GameView) leaveEntries() []throw.Dart {
	var entries []throw.Dart
	for _, id := range v.Mine {
		if !v.Common().Records[id].Left {
			entries = append(entries, throw.Dart{GameID: v.Game.ID, PlayerID: id, Leave: true})
		}
	}
	return entries
}

// LeavingEnds reports whether the viewer leaving the running game (LeaveGame) aborts it:
// too few players, or only bots, would be left (tooFewLeft). It replays the game, so it is
// only for the page's leave button, not for every view.
func (v GameView) LeavingEnds() bool {
	if !v.Started || v.Finished() || v.Game.TournamentID != nil {
		return false
	}
	abort, err := tooFewLeft(v.Game, append(slices.Clip(v.Darts), v.leaveEntries()...))
	return err == nil && abort
}

// LeaveTournament lets an account leave a tournament with all its players. In the lobby
// they are removed (the returned view is empty then). Once it is running, the others play
// on without them (withdraw): the matches they played stay, those they didn't go to their
// opponents without a game (tournament.Result.Walkover).
func (s *Service) LeaveTournament(ctx context.Context, acc account.Account, id int64) (TournamentView, error) {
	unlock, err := s.lock(ctx, "LeaveTournament")
	if err != nil {
		return TournamentView{}, err
	}
	defer unlock()
	v, err := s.Tournament(ctx, acc, id)
	if err != nil {
		return TournamentView{}, err
	}
	switch {
	case v.Invited:
		return TournamentView{}, ErrForbidden // decline the invitation instead
	case v.Tournament.Aborted():
		return TournamentView{}, ErrAborted
	case v.State.Over:
		return TournamentView{}, fmt.Errorf("%w: the tournament is over", ErrInvalid)
	case v.HasLeft:
		return TournamentView{}, fmt.Errorf("%w: you left the tournament already", ErrInvalid)
	}
	if err := s.leaveTournament(ctx, v, true); err != nil {
		return TournamentView{}, err
	}
	// Read it again: leaving may have aborted it. From the lobby the account is no longer in
	// it and has nothing to see, so the view is empty, like LeaveGame's.
	v, err = s.Tournament(ctx, acc, id)
	if errors.Is(err, ErrNotFound) {
		return TournamentView{}, nil
	}
	return v, err
}

// leaveTournament is the leaving of a tournament that isn't over. The caller holds the lock (s.lock).
// Only if the player chose to leave (voluntary) a running tournament counts as left in
// their statistics, not when their account is deleted.
func (s *Service) leaveTournament(ctx context.Context, v TournamentView, voluntary bool) error {
	t := v.Tournament
	if !v.Started { // still in the lobby
		for _, id := range v.Mine {
			if err := s.store.RemoveTournamentParticipant(ctx, t.ID, id); err != nil {
				return err
			}
		}
		s.notifyTournament(t.ID)
		return nil
	}
	// Who has no match left (out of a knockout, or all theirs played) only goes, they
	// don't leave the tournament early.
	left := t.Left()
	var leaving, quits []int64
	for _, id := range v.Mine {
		if left[id] {
			continue
		}
		leaving = append(leaving, id)
		if v.State.Playing(id) {
			quits = append(quits, id)
		}
	}
	if len(leaving) == 0 {
		return nil
	}
	if err := s.withdraw(ctx, t, leaving); err != nil {
		return err
	}
	if voluntary {
		return s.recordQuits(ctx, t.Settings, true, t.ID, quits)
	}
	return nil
}

// withdraw takes the players out of the running tournament: they are marked as left, and
// the games of their matches that are still running are aborted, so those matches go to
// their opponents without a game, like the matches they would have played. When nobody
// who is still in it can win it anymore (tournament.State.Abandoned), the tournament is
// aborted. The caller holds the lock (s.lock).
func (s *Service) withdraw(ctx context.Context, t tournament.Tournament, playerIDs []int64) error {
	if err := s.store.LeaveTournament(ctx, t.ID, playerIDs, s.now()); err != nil {
		return err
	}
	games, err := s.store.ListTournamentGames(ctx, t.ID)
	if err != nil {
		return err
	}
	for _, g := range games {
		if !sharePlayer(g.PlayerIDs(), playerIDs) {
			continue
		}
		v, err := s.build(ctx, g)
		if err != nil {
			return err
		}
		if !v.Finished() {
			if err := s.abortGame(ctx, &g); err != nil {
				return err
			}
		}
	}
	t, err = s.store.GetTournament(ctx, t.ID)
	if err != nil {
		return err
	}
	v, err := s.buildTournament(ctx, t)
	if err != nil {
		return err
	}
	if v.State.Abandoned {
		return s.abortTournament(ctx, &t)
	}
	s.notifyTournament(t.ID)
	return nil
}

// recordQuits stores that the players left a running game or tournament (stats.Quit).
func (s *Service) recordQuits(ctx context.Context, settings game.Settings, isTournament bool, targetID int64, playerIDs []int64) error {
	quits := make([]stats.Quit, len(playerIDs))
	for i, id := range playerIDs {
		quits[i] = stats.Quit{PlayerID: id, Tournament: isTournament, TargetID: targetID, Mode: settings.Mode, Discipline: settings.Discipline}
	}
	return s.store.AddQuits(ctx, quits)
}
