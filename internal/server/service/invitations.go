package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/store"
)

// Invitations returns the games the account was invited to and hasn't answered yet.
func (s *Service) Invitations(ctx context.Context, acc account.Account) ([]GameView, error) {
	games, err := s.store.ListInvitedGames(ctx, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	open := games[:0]
	for _, g := range games {
		if !g.Aborted() {
			open = append(open, g)
		}
	}
	return s.views(ctx, acc, open)
}

// invitedPlayers returns the players of the accounts to invite, by username. Only
// friends can be invited.
func (s *Service) invitedPlayers(ctx context.Context, acc account.Account, usernames []string) ([]int64, error) {
	var invited []int64
	for _, username := range usernames {
		username = account.NormalizeUsername(username)
		if username == "" {
			continue
		}
		other, err := s.store.GetAccountByUsername(ctx, username)
		if errors.Is(err, store.ErrNotFound) {
			return nil, UnknownUserError{Username: username}
		}
		if err != nil {
			return nil, err
		}
		if other.ID == acc.ID {
			return nil, ErrInviteSelf
		}
		friends, err := s.areFriends(ctx, acc.ID, other.ID)
		if err != nil {
			return nil, err
		}
		if !friends {
			return nil, NotFriendError{Username: username}
		}
		invited = append(invited, other.PlayerID)
	}
	return invited, nil
}

// Invite invites a friend of the account to a lobby it plays in; the friend's player
// takes the seat once they accept (Accept).
func (s *Service) Invite(ctx context.Context, acc account.Account, ref LobbyRef, username string) error {
	unlock, err := s.lock(ctx, "Invite")
	if err != nil {
		return err
	}
	defer unlock()
	l, pt, err := s.lobbyFor(ctx, acc, ref)
	if err != nil {
		return err
	}
	if !pt.canPlay {
		return ErrForbidden
	}
	invited, err := s.invitedPlayers(ctx, acc, []string{username})
	switch {
	case err != nil:
		return err
	case len(invited) == 0:
		return fmt.Errorf("%w: no username", ErrInvalid)
	case slices.Contains(playerIDs(l.seats), invited[0]):
		return fmt.Errorf("%w: the player is in already", ErrInvalid)
	case l.Open() && l.Full(len(l.seats)):
		return ErrNoSeat
	}
	return s.addSeat(ctx, l, game.Participant{PlayerID: invited[0], Status: game.InvitationPending})
}

// Accept accepts the invitation of the account's own player to a lobby, on the board if
// one is given (one of the account's, or one other players throw on).
func (s *Service) Accept(ctx context.Context, acc account.Account, ref LobbyRef, boardID *int64) error {
	unlock, err := s.lock(ctx, "Accept")
	if err != nil {
		return err
	}
	defer unlock()
	l, pt, err := s.lobbyFor(ctx, acc, ref)
	if err != nil {
		return err
	}
	if !pt.invited {
		return ErrNotFound
	}
	seat := game.Participant{PlayerID: acc.PlayerID, BoardID: boardID}
	return s.takeSeats(ctx, acc, l.seat(), []game.Participant{seat}, 0, func() error {
		if ref.Tournament {
			err = s.store.AcceptTournamentInvitation(ctx, ref.ID, acc.PlayerID, boardID)
		} else if err = s.store.AcceptInvitation(ctx, ref.ID, acc.PlayerID, boardID); err == nil {
			err = s.takeBoard(ctx, boardID, ref.ID)
		}
		if err != nil {
			return err
		}
		return s.seatsChanged(ctx, ref)
	})
}

// Decline declines the invitation of the account's own player to a lobby.
func (s *Service) Decline(ctx context.Context, acc account.Account, ref LobbyRef) error {
	unlock, err := s.lock(ctx, "Decline")
	if err != nil {
		return err
	}
	defer unlock()
	l, pt, err := s.lobbyFor(ctx, acc, ref)
	if err != nil {
		return err
	}
	if !pt.invited {
		return ErrNotFound
	}
	return s.removeSeat(ctx, l, acc.PlayerID)
}

// Withdraw lets a player of a lobby take back an invitation nobody answered yet.
func (s *Service) Withdraw(ctx context.Context, acc account.Account, ref LobbyRef, playerID int64) error {
	unlock, err := s.lock(ctx, "Withdraw")
	if err != nil {
		return err
	}
	defer unlock()
	l, pt, err := s.lobbyFor(ctx, acc, ref)
	if err != nil {
		return err
	}
	if !pt.canPlay {
		return ErrForbidden
	}
	if !l.pending(playerID) {
		return fmt.Errorf("%w: player %d has no pending invitation", ErrInvalid, playerID)
	}
	return s.removeSeat(ctx, l, playerID)
}
