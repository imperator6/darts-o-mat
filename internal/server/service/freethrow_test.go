package service

import (
	"context"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
)

func freeThrowGame(playerIDs ...int64) game.Game {
	g := game.Game{Settings: game.Settings{Mode: game.ModeFreeThrow, Rules: &freethrow.Settings{}}}
	for _, id := range playerIDs {
		g.Participants = append(g.Participants, game.Participant{PlayerID: id})
	}
	return g
}

// In free throw one player goes on alone after the other left, nobody counts as having left
// early, and the game ends with the last one leaving.
func TestFreeThrowGoesOnAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)

	v, err := createGame(ctx, s, anna, freeThrowGame(anna.PlayerID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if v, err = acceptGame(ctx, s, ben, id, nil); err != nil || !v.Started {
		t.Fatalf("ben accepts: started %v, %v", v.Started, err)
	}
	for range 3 { // anna's visit
		if v, err = s.AddDart(ctx, anna, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if v, err = s.AddDart(ctx, ben, id, t20); err != nil { // ben's first dart
		t.Fatal(err)
	}
	if v.Common().GameOver {
		t.Fatal("free throw is over")
	}

	if v, err = s.LeaveGame(ctx, ben, id); err != nil {
		t.Fatal(err)
	}
	if v.Game.Aborted() || !v.HasLeft || v.CanThrow {
		t.Fatalf("ben after leaving: aborted %v, left %v, can throw %v; want him out and the game going on", v.Game.Aborted(), v.HasLeft, v.CanThrow)
	}
	// Anna throws on alone, round after round.
	for range 6 {
		if v, err = s.AddDart(ctx, anna, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if cur := v.Common().CurrentPlayerID; cur == nil || *cur != anna.PlayerID || v.Common().Round != 4 {
		t.Errorf("anna alone: up %v in round %d, want anna in round 4", cur, v.Common().Round)
	}

	if v, err = s.LeaveGame(ctx, anna, id); err != nil || !v.Game.Aborted() {
		t.Fatalf("anna leaves last: aborted %v, %v; want the game aborted", v.Game.Aborted(), err)
	}
	quits, err := s.store.ListQuits(ctx, []int64{anna.PlayerID, ben.PlayerID})
	if err != nil || len(quits) != 0 {
		t.Errorf("quits = %+v, %v; want none from leaving free throw", quits, err)
	}
}

// A game without a winner takes no bots, and can't be open for strangers, played in legs or
// sets, with a bull-off, or as a quick match.
func TestFreeThrowRefusesWhatNeedsAWinner(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newBotService(t)
	anna := register(t, s, "anna")

	v, err := s.CreateGame(ctx, anna, freeThrowGame(), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddBot(ctx, anna, v.Game.ID, 20_000); !errors.Is(err, ErrNoBots) {
		t.Errorf("a bot in free throw: %v, want ErrNoBots", err)
	}

	for name, change := range map[string]func(*game.Game){
		"open":     func(g *game.Game) { g.Lobby, g.TurnSeconds = game.Lobby{Seats: 2}, 60 },
		"legs":     func(g *game.Game) { g.Legs = 2 },
		"sets":     func(g *game.Game) { g.Sets = 2 },
		"bull-off": func(g *game.Game) { g.BullOff = true },
	} {
		g := freeThrowGame()
		change(&g)
		if _, err := s.CreateGame(ctx, anna, g, 0, nil); !errors.Is(err, game.ErrNoWinner) || !errors.Is(err, ErrInvalid) {
			t.Errorf("free throw with %s: %v, want ErrNoWinner (an ErrInvalid)", name, err)
		}
	}
	if _, err := s.QuickMatch(ctx, anna, game.ModeFreeThrow, game.StandardDiscipline, nil); !errors.Is(err, game.ErrNoWinner) || !errors.Is(err, ErrInvalid) {
		t.Errorf("quick match of free throw: %v, want ErrNoWinner (an ErrInvalid)", err)
	}
}

// At the round limit free throw is over without a winner, and can be played again.
func TestFreeThrowEndsAtTheRoundLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	g := freeThrowGame(anna.PlayerID)
	g.RoundLimit = game.MinRoundLimit
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	for range game.MinRoundLimit * 3 {
		if v, err = s.AddDart(ctx, anna, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if c := v.Common(); !c.GameOver || c.WinnerID != nil || v.Game.Aborted() {
		t.Fatalf("after %d rounds: over %v, winner %v, aborted %v; want over without a winner", game.MinRoundLimit, c.GameOver, c.WinnerID, v.Game.Aborted())
	}
	if _, err := s.AddDart(ctx, anna, id, t20); err == nil {
		t.Error("a dart after the round limit was taken")
	}
	r, err := s.Rematch(ctx, anna, id)
	if err != nil {
		t.Fatal(err)
	}
	if r.Game.Mode != game.ModeFreeThrow || r.Game.RoundLimit != game.MinRoundLimit {
		t.Errorf("rematch: %s with a round limit of %d, want free throw with %d", r.Game.Mode, r.Game.RoundLimit, game.MinRoundLimit)
	}
}
