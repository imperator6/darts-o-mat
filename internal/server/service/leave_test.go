package service

import (
	"context"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
)

func TestLeaveGame(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)

	v, err := createGame(ctx, s, anna, x01Game(anna.PlayerID), []string{"ben", "carla"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if _, err := s.LeaveGame(ctx, ben, id); !errors.Is(err, ErrForbidden) {
		t.Errorf("ben declines by leaving before he accepted: got %v, want ErrForbidden", err)
	}
	_, _ = acceptGame(ctx, s, ben, id, nil)
	_, _ = acceptGame(ctx, s, carla, id, nil)

	for range 3 { // anna's visit
		if _, err := s.AddDart(ctx, anna, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if v, err = s.AddDart(ctx, ben, id, t20); err != nil {
		t.Fatal(err)
	}
	for _, d := range v.Darts {
		if d.PlayerID == 0 {
			t.Fatalf("a dart without its player: %+v", d)
		}
	}
	if v.Darts[0].PlayerID != anna.PlayerID || v.Darts[3].PlayerID != ben.PlayerID {
		t.Errorf("thrown by %d and %d, want anna %d and ben %d", v.Darts[0].PlayerID, v.Darts[3].PlayerID, anna.PlayerID, ben.PlayerID)
	}

	if v.LeavingEnds() {
		t.Error("ben leaving three players ends the game, want it to go on")
	}

	// Ben leaves while up: carla throws next, and ben can look at the game only.
	v, err = s.LeaveGame(ctx, ben, id)
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasLeft || v.CanThrow || v.Game.Aborted() {
		t.Fatalf("ben after leaving: left %v, can throw %v, aborted %v; want left, no throwing, game goes on", v.HasLeft, v.CanThrow, v.Game.Aborted())
	}
	if cur := v.Common().CurrentPlayerID; cur == nil || *cur != carla.PlayerID {
		t.Fatalf("current player %v, want carla", cur)
	}
	if _, err := s.AddDart(ctx, ben, id, t20); !errors.Is(err, ErrForbidden) {
		t.Errorf("ben throws after leaving: got %v, want ErrForbidden", err)
	}
	if _, err := s.LeaveGame(ctx, ben, id); !errors.Is(err, ErrInvalid) {
		t.Errorf("ben leaves twice: got %v, want ErrInvalid", err)
	}
	if _, err := s.UndoDart(ctx, anna, id); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna takes back ben's leaving: got %v, want ErrForbidden", err)
	}
	// The others go round without him.
	for range 3 {
		if _, err := s.AddDart(ctx, carla, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if v, _ = s.Game(ctx, anna, id); *v.Common().CurrentPlayerID != anna.PlayerID {
		t.Errorf("after carla: current player %d, want anna", *v.Common().CurrentPlayerID)
	}
	if left := v.Common().Records[ben.PlayerID]; !left.Left {
		t.Error("ben isn't marked as having left")
	}

	// With only two players left, leaving ends the game.
	if v, _ := s.Game(ctx, carla, id); !v.LeavingEnds() {
		t.Error("carla leaving the last two: doesn't end the game, want the leave button to say so")
	}
	if v, err = s.LeaveGame(ctx, carla, id); err != nil || !v.Game.Aborted() {
		t.Errorf("carla leaves the last two: aborted %v, %v; want the game aborted", v.Game.Aborted(), err)
	}
}

func TestLeaveTheLobby(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")

	// A game for three still waits after ben took a seat.
	g := x01Game(anna.PlayerID)
	g.Seats = 3
	g.Settings.TurnSeconds = 60
	v, _ := createGame(ctx, s, anna, g, nil)
	if _, err := joinGame(ctx, s, ben, v.Game.ID, nil); err != nil {
		t.Fatal(err)
	}
	gv, err := s.LeaveGame(ctx, ben, v.Game.ID)
	if err != nil || gv.Game.ID != 0 {
		t.Fatalf("leave the lobby: %+v, %v; want an empty view", gv.Game.ID, err)
	}
	if l, _ := s.OpenLobbies(ctx, ben); len(l) != 1 || len(l[0].Joined) != 1 {
		t.Errorf("open games for ben = %+v, want the game with its seat free again", l)
	}
	if _, err := s.Game(ctx, ben, v.Game.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ben looks at a game he left: got %v, want ErrNotFound", err)
	}
}

// Who leaves while bulling off is out of it, the others bull off on.
func TestLeaveWhileBullingOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	g := x01Game(anna.PlayerID)
	g.BullOff = true
	v, _ := createGame(ctx, s, anna, g, []string{"ben", "carla"})
	_, _ = acceptGame(ctx, s, ben, v.Game.ID, nil)
	_, _ = acceptGame(ctx, s, carla, v.Game.ID, nil)

	// Anna is up and leaves: ben throws next.
	v, err := s.LeaveGame(ctx, anna, v.Game.ID)
	if err != nil {
		t.Fatalf("leave while bulling off: %v", err)
	}
	if v.Game.Aborted() || !v.HasLeft {
		t.Fatalf("after anna left: aborted %v, left %v; want the game on without her", v.Game.Aborted(), v.HasLeft)
	}
	if cur := v.Common().CurrentPlayerID; cur == nil || *cur != ben.PlayerID {
		t.Errorf("current player %v, want ben", cur)
	}

	// Ben leaves too: carla would be alone, the game is aborted.
	v, err = s.LeaveGame(ctx, ben, v.Game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Game.Aborted() {
		t.Error("the game isn't aborted with one player left")
	}
}

// Nobody is the host: whoever created the game can leave it like the others.
func TestTheCreatorCanLeaveToo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	papa, _ := s.CreateGuest(ctx, anna, "Papa")
	v, _ := createGame(ctx, s, anna, x01Game(anna.PlayerID, papa.ID), []string{"ben", "carla"})
	_, _ = acceptGame(ctx, s, ben, v.Game.ID, nil)
	_, _ = acceptGame(ctx, s, carla, v.Game.ID, nil)

	// Anna leaves with her guest: ben and carla play on.
	v, err := s.LeaveGame(ctx, anna, v.Game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if v.Game.Aborted() || !v.HasLeft || !v.Common().Records[papa.ID].Left || !v.Common().Records[anna.PlayerID].Left {
		t.Fatalf("after anna left: aborted %v, left %v, papa left %v; want both gone and the game on", v.Game.Aborted(), v.HasLeft, v.Common().Records[papa.ID].Left)
	}
	if cur := v.Common().CurrentPlayerID; cur == nil || *cur != ben.PlayerID {
		t.Errorf("current player %v, want ben", cur)
	}
	if _, err := s.AddDart(ctx, ben, v.Game.ID, t20); err != nil {
		t.Errorf("ben throws: %v", err)
	}
}

func TestLeavingCountsForWhoLeft(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	v, _ := createGame(ctx, s, anna, x01Game(anna.PlayerID), []string{"ben", "carla"})
	id := v.Game.ID
	_, _ = acceptGame(ctx, s, ben, id, nil)
	_, _ = acceptGame(ctx, s, carla, id, nil)

	left := func(acc account.Account) int {
		got, err := s.Stats(ctx, acc, stats.Filter{})
		if err != nil {
			t.Fatal(err)
		}
		return got[0].X01.GamesLeft
	}
	if _, err := s.LeaveGame(ctx, ben, id); err != nil { // the others play on
		t.Fatal(err)
	}
	if _, err := s.LeaveGame(ctx, carla, id); err != nil { // anna alone: the game is aborted
		t.Fatal(err)
	}
	if a, b, c := left(anna), left(ben), left(carla); a != 0 || b != 1 || c != 1 {
		t.Errorf("games left: anna %d, ben %d, carla %d; want 0, 1, 1", a, b, c)
	}
}

// tournamentsLeft is how many tournaments the account's own player left early.
func tournamentsLeft(t *testing.T, s *Service, acc account.Account) int {
	t.Helper()
	got, err := s.Stats(context.Background(), acc, stats.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	return got[0].X01.TournamentsLeft
}

// Whoever leaves a running tournament is out of it: the others play on, and the matches
// of who left go to their opponents without a game.
func TestLeaveRunningTournament(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla, dora := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla"), register(t, s, "dora")
	for _, friend := range []account.Account{ben, carla, dora} {
		befriend(t, s, anna, friend)
	}
	v, err := createTournament(ctx, s, anna, quickTournament(tournament.Knockout, anna.PlayerID), []string{"ben", "carla", "dora"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Tournament.ID
	for _, acc := range []account.Account{ben, carla, dora} {
		if _, err := acceptTournament(ctx, s, acc, id, nil); err != nil {
			t.Fatal(err)
		}
	}
	// Semi-finals in the order of the seats: anna–dora and ben–carla.
	semi1, err := s.StartMatch(ctx, anna, id, 0)
	if err != nil {
		t.Fatal(err)
	}

	// Dora leaves during her semi-final: its game is aborted, anna goes on without it.
	if v, err = s.LeaveTournament(ctx, dora, id); err != nil || !v.HasLeft || v.CanPlay {
		t.Fatalf("dora leaving: left %v, can play %v, %v", v.HasLeft, v.CanPlay, err)
	}
	if gv, _ := s.Game(ctx, anna, semi1.Game.ID); !gv.Game.Aborted() {
		t.Error("the game of dora's semi-final is still running")
	}
	v, _ = s.Tournament(ctx, anna, id)
	if r := v.State.Matches[0].Result; v.Tournament.Aborted() || r == nil || !r.Walkover || r.WinnerID != anna.PlayerID {
		t.Fatalf("after dora left: aborted %v, semi-final %+v; want anna through without a game", v.Tournament.Aborted(), r)
	}
	if _, err := s.LeaveTournament(ctx, dora, id); !errors.Is(err, ErrInvalid) {
		t.Errorf("dora leaving again: %v, want ErrInvalid", err)
	}
	// Out of it, dora is free for another game; leaving with a match to play counts as left.
	if _, err := createGame(ctx, s, dora, x01Game(dora.PlayerID), nil); err != nil {
		t.Errorf("dora's next game: %v", err)
	}
	if got := tournamentsLeft(t, s, dora); got != 1 {
		t.Errorf("dora left %d tournaments, want 1", got)
	}

	// Ben beats carla; carla is out and goes, which doesn't count as leaving early.
	semi2, err := s.StartMatch(ctx, ben, id, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, ben, semi2.Game.ID, d20); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LeaveTournament(ctx, carla, id); err != nil {
		t.Fatal(err)
	}
	if got := tournamentsLeft(t, s, carla); got != 0 {
		t.Errorf("carla left %d tournaments after she was out, want 0", got)
	}

	// Ben leaves the final from its game: anna wins the tournament.
	final, err := s.StartMatch(ctx, ben, id, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LeaveGame(ctx, ben, final.Game.ID); err != nil {
		t.Fatal(err)
	}
	v, _ = s.Tournament(ctx, anna, id)
	if v.Tournament.Aborted() || !v.State.Over || *v.State.WinnerID != anna.PlayerID {
		t.Errorf("after ben left the final: aborted %v, over %v; want anna to win", v.Tournament.Aborted(), v.State.Over)
	}
}

// When nobody who is still in a tournament can win it anymore, leaving aborts it.
func TestLeaveTournamentNobodyCanWin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, carla := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "carla")
	befriend(t, s, anna, ben)
	befriend(t, s, anna, carla)
	papa, err := s.CreateGuest(ctx, anna, "Papa")
	if err != nil {
		t.Fatal(err)
	}
	v, err := createTournament(ctx, s, anna, quickTournament(tournament.Knockout, anna.PlayerID, papa.ID), []string{"ben", "carla"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Tournament.ID
	_, _ = acceptTournament(ctx, s, ben, id, nil)
	_, _ = acceptTournament(ctx, s, carla, id, nil)
	// Semi-finals anna–carla and Papa–ben: anna's players win both.
	for match := range 2 {
		g, err := s.StartMatch(ctx, anna, id, match)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.AddDart(ctx, anna, g.Game.ID, d20); err != nil {
			t.Fatal(err)
		}
	}
	// Anna leaves with both finalists: ben and carla are still in, but out of the bracket.
	if v, err = s.LeaveTournament(ctx, anna, id); err != nil || !v.Tournament.Aborted() {
		t.Errorf("anna leaving the final of her players: aborted %v, %v; want it aborted", v.Tournament.Aborted(), err)
	}
}

func TestGameWithoutPlayersLeftIsDeleted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)

	// Everybody who creates a game takes part in it.
	if _, err := createGame(ctx, s, anna, x01Game(), []string{"ben"}); !errors.Is(err, ErrInvalid) {
		t.Errorf("a game without a player of the creator: got %v, want ErrInvalid", err)
	}

	// A game that nobody accepted is gone when the last player leaves it.
	v, err := createGame(ctx, s, anna, x01Game(anna.PlayerID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LeaveGame(ctx, anna, v.Game.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Decline(ctx, ben, GameLobby(v.Game.ID)); !errors.Is(err, ErrNotFound) {
		t.Errorf("declining a game that is gone: got %v, want ErrNotFound", err)
	}
}

// There is no "abort": leaving a game with all your players ends it if fewer than two are
// left, which is all there is to aborting a game of one account.
func TestLeavingEndsAGameOfOneAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	guest, _ := s.CreateGuest(ctx, anna, "Gast")

	older, err := createGame(ctx, s, anna, withBoard(x01Game(guest.ID), keller.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := createGame(ctx, s, anna, withBoard(x01Game(anna.PlayerID), keller.ID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acceptGame(ctx, s, ben, v.Game.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddDart(ctx, anna, v.Game.ID, t20); err != nil {
		t.Fatal(err)
	}

	// Ben alone with anna: either leaving ends the game.
	v, err = s.LeaveGame(ctx, ben, v.Game.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Game.Aborted() || v.CanThrow || len(v.Darts) != 1 {
		t.Errorf("aborted game: aborted=%v can_throw=%v darts=%d, want aborted, no throwing, dart kept", v.Game.Aborted(), v.CanThrow, len(v.Darts))
	}
	if _, err := s.LeaveGame(ctx, anna, v.Game.ID); !errors.Is(err, ErrAborted) {
		t.Errorf("leave twice: got %v, want ErrAborted", err)
	}
	if _, err := s.AddDart(ctx, anna, v.Game.ID, t20); !errors.Is(err, ErrAborted) {
		t.Errorf("dart after abort: got %v, want ErrAborted", err)
	}
	if _, err := s.UndoDart(ctx, anna, v.Game.ID); !errors.Is(err, ErrAborted) {
		t.Errorf("undo after abort: got %v, want ErrAborted", err)
	}

	// The camera ignores the aborted game; the older one lost the board to it.
	if _, err := s.AddBoardDart(ctx, keller, t20); !errors.Is(err, ErrNoActiveGame) {
		t.Errorf("board dart after the abort: got %v, want ErrNoActiveGame", err)
	}
	if o, _ := s.Game(ctx, anna, older.Game.ID); o.HasBoard() {
		t.Error("the older game still has the board")
	}

	// A finished game can't be left.
	short := x01Game(anna.PlayerID)
	short.Rules.(*x01.Settings).StartScore = 40
	sv, _ := createGame(ctx, s, anna, short, nil)
	if _, err := s.AddDart(ctx, anna, sv.Game.ID, throw.Dart{Number: 20, Segment: dartboard.Double}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LeaveGame(ctx, anna, sv.Game.ID); !errors.Is(err, turn.ErrGameOver) {
		t.Errorf("leave a finished game: got %v, want turn.ErrGameOver", err)
	}

	// Leaving the lobby removes the game, and the invitation to it with it.
	lobby, _ := createGame(ctx, s, anna, x01Game(anna.PlayerID), []string{"ben"})
	if gv, err := s.LeaveGame(ctx, anna, lobby.Game.ID); err != nil || gv.Game.ID != 0 {
		t.Fatalf("leave the lobby: %v, %v", gv.Game.ID, err)
	}
	if invs, err := s.Invitations(ctx, ben); err != nil || len(invs) != 0 {
		t.Errorf("invitations after the creator left: got %d, %v, want none", len(invs), err)
	}
}
