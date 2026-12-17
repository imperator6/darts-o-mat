package service

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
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

func TestTargetTrainingStats(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := newService(t)
	var offset time.Duration
	s.now = func() time.Time { return time.Now().Add(offset) }
	anna := register(t, s, "anna")
	play := func(settings game.Settings, darts []throw.Dart) GameView {
		t.Helper()
		g := game.Game{Settings: settings, Participants: []game.Participant{{PlayerID: anna.PlayerID}}}
		v, err := createGame(ctx, s, anna, g, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range darts {
			v, err = s.AddDart(ctx, anna, v.Game.ID, d)
			if err != nil {
				t.Fatal(err)
			}
		}
		return v
	}

	var clockDarts []throw.Dart
	for number := uint8(1); number <= 20; number += 3 {
		clockDarts = append(clockDarts, throw.Dart{Number: number, Segment: dartboard.Triple})
	}
	clockDarts = append(clockDarts,
		throw.Dart{Number: 20, Segment: dartboard.Double},
		throw.Dart{Number: 25, Segment: dartboard.Bullseye},
	)
	clock := play(game.Settings{Mode: game.ModeAroundTheClock, Rules: &aroundtheclock.Settings{Bull: true, MultiplierSkips: true}}, clockDarts)
	old := stats.ResultsOf(clock.Game, clock.State)
	if len(old) != 1 {
		t.Fatalf("want one clock result, got %+v", old)
	}
	old[0].TargetAttempts = nil // a result stored before target attempts were counted
	if err := s.store.AddResults(ctx, old); err != nil {
		t.Fatal(err)
	}
	play(game.Settings{Mode: game.ModeSegmentTraining, Rules: &segmenttraining.Settings{First: 20, Last: 20, Double: true, Hits: 1}},
		[]throw.Dart{{Number: 20, Segment: dartboard.Single}, {Number: 20, Segment: dartboard.Double}})

	check := func(filter stats.Filter, want targets.KindCounts) stats.Summary {
		t.Helper()
		summaries, err := s.Stats(ctx, anna, filter)
		if err != nil {
			t.Fatal(err)
		}
		if got := summaries[0].TargetAttempts; !maps.Equal(got, want) {
			t.Fatalf("target attempts for %+v = %+v, want %+v", filter, got, want)
		}
		return summaries[0]
	}
	all := stats.Filter{Mode: stats.TargetTraining}
	legacy := targets.KindCounts{"any": {Hits: 7, Attempts: 7}, "bull": {Hits: 1, Attempts: 2}}
	check(all, legacy)
	offset += game.CompleteAfter + time.Second
	check(all, targets.KindCounts{"any": legacy["any"], "bull": legacy["bull"], "double": {Hits: 1, Attempts: 2}})
	check(stats.Filter{Mode: game.ModeAroundTheClock}, legacy)
	check(stats.Filter{Mode: game.ModeSegmentTraining, Discipline: game.TrainingDoubles}, targets.KindCounts{"double": {Hits: 1, Attempts: 2}})
	check(stats.Filter{Mode: stats.TargetTraining, Opponents: stats.AgainstBots}, nil)
	stored, err := s.store.ListResults(ctx, []int64{anna.PlayerID})
	if err != nil || len(stored) != 2 || stored[0].TargetAttempts == nil || !maps.Equal(*stored[0].TargetAttempts, legacy) {
		t.Fatalf("legacy breakdown not stored: %+v, %v", stored, err)
	}
}
