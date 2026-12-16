package service

import (
	"context"
	"fmt"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

// CreateGame creates a game in its lobby, with the settings of g (and its Lobby: seats for
// strangers, only with boards), and a player of the account in it (0: its own player; a
// guest, e.g. while the account's own player plays on another board), on the board if one
// is given. Its other players are added and friends invited in the lobby (AddPlayer,
// Invite), then a player starts it (Start). Nobody owns the game: the account has no more
// rights in it than the others. The settings become the account's last of the mode, which
// the start form shows again (NewSettings).
func (s *Service) CreateGame(ctx context.Context, acc account.Account, g game.Game, playerID int64, boardID *int64) (GameView, error) {
	v, err := s.createGame(ctx, acc, g, playerID, boardID)
	if err != nil {
		return v, err
	}
	return v, s.store.SetLastSettings(ctx, acc.ID, v.Game.Settings)
}

// createGame is CreateGame without remembering the settings: a quick match has its own.
func (s *Service) createGame(ctx context.Context, acc account.Account, g game.Game, playerID int64, boardID *int64) (GameView, error) {
	g.ID, g.StartedAt, g.CompletedAt, g.AbortedAt, g.TournamentID, g.RematchOf = 0, nil, nil, nil, nil, nil
	g.Settings = g.Settings.WithDefaults()
	g.Participants = []game.Participant{{PlayerID: firstPlayer(acc, playerID), Status: game.InvitationAccepted, BoardID: boardID}}
	if err := g.Validate(); err != nil {
		return GameView{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	unlock, err := s.lock(ctx, "createGame")
	if err != nil {
		return GameView{}, err
	}
	defer unlock()
	if err := s.checkOwnPlayers(ctx, acc, g.PlayerIDs()); err != nil {
		return GameView{}, err
	}
	err = s.takeSeats(ctx, acc, seat{lobby: g.Lobby, holdsBoards: true, noWinner: g.Mode.NoWinner()}, g.Participants, 0, func() error {
		if err := s.store.CreateGame(ctx, &g); err != nil {
			return err
		}
		return s.takeBoard(ctx, boardID, g.ID)
	})
	if err != nil {
		return GameView{}, err
	}
	return s.Game(ctx, acc, g.ID)
}

// CreateTournament creates a tournament in its lobby, like CreateGame, and remembers its
// settings as well.
func (s *Service) CreateTournament(ctx context.Context, acc account.Account, t tournament.Tournament, playerID int64, boardID *int64) (TournamentView, error) {
	t.ID, t.StartedAt, t.CompletedAt, t.AbortedAt = 0, nil, nil, nil
	t.Settings = t.Settings.WithDefaults()
	playerID = firstPlayer(acc, playerID)
	t.Participants = []tournament.Participant{{PlayerID: playerID, Status: game.InvitationAccepted, BoardID: boardID}}
	if err := t.Validate(); err != nil {
		return TournamentView{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	unlock, err := s.lock(ctx, "CreateTournament")
	if err != nil {
		return TournamentView{}, err
	}
	defer unlock()
	if err := s.checkOwnPlayers(ctx, acc, []int64{playerID}); err != nil {
		return TournamentView{}, err
	}
	seats := []game.Participant{{PlayerID: playerID, BoardID: boardID}}
	if err := s.takeSeats(ctx, acc, seat{lobby: t.Lobby, tournament: true}, seats, 0, func() error { return s.store.CreateTournament(ctx, &t) }); err != nil {
		return TournamentView{}, err
	}
	if err := s.store.SetLastSettings(ctx, acc.ID, t.Settings); err != nil {
		return TournamentView{}, err
	}
	return s.tournamentView(ctx, acc, t)
}

// firstPlayer is the player a new game or tournament begins with: the one chosen, else the
// account's own.
func firstPlayer(acc account.Account, playerID int64) int64 {
	if playerID == 0 {
		return acc.PlayerID
	}
	return playerID
}
