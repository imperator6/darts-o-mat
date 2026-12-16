package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/store"
	"golang.org/x/crypto/bcrypt"
)

func newService(t *testing.T) *Service {
	t.Helper()
	st, err := store.NewSQLite(context.Background(), "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })                    // the in-memory database is gone with it, also for -count
	s := New(st, Options{PasswordCost: bcrypt.MinCost}) // fast hashes
	s.shuffle = func(int, func(i, j int)) {}            // the order the players took their seats
	return s
}

func register(t *testing.T, s *Service, username string) account.Account {
	t.Helper()
	a, err := s.Register(context.Background(), username, "", "", "password")
	if err != nil {
		t.Fatalf("register %s: %v", username, err)
	}
	s.seen(context.Background(), a) // online, as after the request that registered
	return a
}

// befriend makes a and b friends.
func befriend(t *testing.T, s *Service, a, b account.Account) {
	t.Helper()
	ctx := context.Background()
	if err := s.RequestFriend(ctx, a, b.Username); err != nil {
		t.Fatalf("%s requests %s: %v", a.Username, b.Username, err)
	}
	if err := s.AcceptFriend(ctx, b, a.ID); err != nil {
		t.Fatalf("%s accepts %s: %v", b.Username, a.Username, err)
	}
}

func x01Game(playerIDs ...int64) game.Game {
	g := game.Game{Settings: game.Settings{Mode: game.ModeX01, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}}
	for _, id := range playerIDs {
		g.Participants = append(g.Participants, game.Participant{PlayerID: id})
	}
	return g
}

// withBoard puts all players of the game on the board.
func withBoard(g game.Game, boardID int64) game.Game {
	for i := range g.Participants {
		g.Participants[i].BoardID = &boardID
	}
	return g
}

var t20 = throw.Dart{Number: 20, Segment: dartboard.Triple}

// isError reports whether err wraps an error of type E.
func isError[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

// The helpers below make a game or tournament the way most tests need it, through the
// lobby: begin with the first of its players (the account's own or a guest), add the
// others, invite the friends, and start it once nobody is waited for. The lobby itself is
// tested in seats_test.go.

// gameView is the view of a game without a viewer, as the cameras' changes see it: their
// answer is only the game's id.
func gameView(t *testing.T, s *Service, gameID int64) GameView {
	t.Helper()
	ctx := context.Background()
	g, err := s.store.GetGame(ctx, gameID)
	if err != nil {
		t.Fatal(err)
	}
	v, err := s.build(ctx, g)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func createGame(ctx context.Context, s *Service, acc account.Account, g game.Game, invite []string) (GameView, error) {
	if len(g.Participants) == 0 {
		return GameView{}, fmt.Errorf("%w: no player", ErrInvalid)
	}
	first := g.Participants[0]
	v, err := s.CreateGame(ctx, acc, g, first.PlayerID, first.BoardID)
	if err != nil {
		return v, err
	}
	ref := GameLobby(v.Game.ID)
	for _, p := range g.Participants[1:] {
		if err := s.AddPlayer(ctx, acc, ref, p.PlayerID); err != nil {
			return v, err
		}
		if err := s.SetSeatBoard(ctx, acc, ref, p.PlayerID, p.BoardID); err != nil {
			return v, err
		}
	}
	for _, username := range invite {
		if err := s.Invite(ctx, acc, ref, username); err != nil {
			return v, err
		}
	}
	return startIfReady(ctx, s, acc, v.Game.ID)
}

// startIfReady starts a game that isn't open for strangers once nobody is waited for, as
// a player would.
func startIfReady(ctx context.Context, s *Service, acc account.Account, id int64) (GameView, error) {
	v, err := s.Game(ctx, acc, id)
	if err != nil || v.Started || !v.CanStart || v.Game.Open() {
		return v, err
	}
	if err := s.Start(ctx, acc, GameLobby(id)); err != nil {
		return v, err
	}
	return s.Game(ctx, acc, id)
}

func acceptGame(ctx context.Context, s *Service, acc account.Account, id int64, boardID *int64) (GameView, error) {
	if err := s.Accept(ctx, acc, GameLobby(id), boardID); err != nil {
		return GameView{}, err
	}
	return startIfReady(ctx, s, acc, id)
}

func joinGame(ctx context.Context, s *Service, acc account.Account, id int64, boardID *int64) (GameView, error) {
	if err := s.Join(ctx, acc, GameLobby(id), boardID); err != nil {
		return GameView{}, err
	}
	return s.Game(ctx, acc, id)
}

func withdrawGame(ctx context.Context, s *Service, acc account.Account, id, playerID int64) (GameView, error) {
	if err := s.Withdraw(ctx, acc, GameLobby(id), playerID); err != nil {
		return GameView{}, err
	}
	return startIfReady(ctx, s, acc, id)
}

func createTournament(ctx context.Context, s *Service, acc account.Account, t tournament.Tournament, invite []string) (TournamentView, error) {
	if len(t.Participants) == 0 {
		return TournamentView{}, fmt.Errorf("%w: no player", ErrInvalid)
	}
	first := t.Participants[0]
	v, err := s.CreateTournament(ctx, acc, t, first.PlayerID, first.BoardID)
	if err != nil {
		return v, err
	}
	ref := TournamentLobby(v.Tournament.ID)
	for _, p := range t.Participants[1:] {
		if err := s.AddPlayer(ctx, acc, ref, p.PlayerID); err != nil {
			return v, err
		}
		if err := s.SetSeatBoard(ctx, acc, ref, p.PlayerID, p.BoardID); err != nil {
			return v, err
		}
	}
	for _, username := range invite {
		if err := s.Invite(ctx, acc, ref, username); err != nil {
			return v, err
		}
	}
	return startTournamentIfReady(ctx, s, acc, v.Tournament.ID)
}

func startTournamentIfReady(ctx context.Context, s *Service, acc account.Account, id int64) (TournamentView, error) {
	v, err := s.Tournament(ctx, acc, id)
	if err != nil || v.Started || !v.CanStart || v.Tournament.Open() || len(v.Players) < tournament.MinPlayers {
		return v, err
	}
	if err := s.Start(ctx, acc, TournamentLobby(id)); err != nil {
		return v, err
	}
	return s.Tournament(ctx, acc, id)
}

func acceptTournament(ctx context.Context, s *Service, acc account.Account, id int64, boardID *int64) (TournamentView, error) {
	if err := s.Accept(ctx, acc, TournamentLobby(id), boardID); err != nil {
		return TournamentView{}, err
	}
	return startTournamentIfReady(ctx, s, acc, id)
}

func joinTournament(ctx context.Context, s *Service, acc account.Account, id int64, boardID *int64) (TournamentView, error) {
	if err := s.Join(ctx, acc, TournamentLobby(id), boardID); err != nil {
		return TournamentView{}, err
	}
	return s.Tournament(ctx, acc, id)
}
