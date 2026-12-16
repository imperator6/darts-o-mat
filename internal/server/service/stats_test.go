package service

import (
	"context"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestStats(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, _ := s.CreateGuest(ctx, anna, "Papa")

	g := x01Game(anna.PlayerID, guest.ID)
	g.Rules.(*x01.Settings).StartScore = 40
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Anna checks out with her first dart and wins at once.
	if _, err := s.AddDart(ctx, anna, v.Game.ID, throw.Dart{Number: 20, Segment: dartboard.Double}); err != nil {
		t.Fatal(err)
	}

	// A running game doesn't count.
	running, _ := createGame(ctx, s, anna, x01Game(anna.PlayerID), nil)
	if _, err := s.AddDart(ctx, anna, running.Game.ID, t20); err != nil {
		t.Fatal(err)
	}

	summaries, err := s.Stats(ctx, anna, stats.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(summaries) != 2 {
		t.Fatalf("got %d summaries, want anna and her guest", len(summaries))
	}
	if got := summaries[0].X01; got.Games != 1 || got.Wins != 1 || got.Darts != 1 || got.Average != 120 || got.HighestCheckout != 40 || got.BestLeg != 1 {
		t.Errorf("anna's stats = %+v", got)
	}
	if got := summaries[1].X01; got.Games != 1 || got.Wins != 0 || got.Darts != 0 || got.Average != 0 || got.BestLeg != 0 {
		t.Errorf("guest's stats = %+v", got)
	}
}
