package targets

import (
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestProgressAndHits(t *testing.T) {
	t.Parallel()
	rules := Rules{
		Goal: 4, Score: Steps,
		Target: func(pos Position, _ *turn.Turn) Target {
			if pos.Steps >= 3 {
				return Target{Number: dartboard.BullNumber}
			}
			return Target{Number: 1}
		},
		Advance: func(progress int, segment dartboard.Segment) int {
			return progress + segment.Multiplier()
		},
	}
	log := turn.Log{Entries: []throw.Dart{
		{ID: 1, Number: 1, Segment: dartboard.Triple},
		{ID: 2, Number: 1, Segment: dartboard.Single},
		{ID: 3, Number: dartboard.BullNumber, Segment: dartboard.Bullseye},
	}}
	st, err := rules.PlayLog([]int64{1}, log)
	if err != nil {
		t.Fatal(err)
	}
	p := st.Players[0]
	if p.Progress != 5 || p.Stats.Hits != 2 || p.Stats.Darts != 3 || p.Legs != 1 {
		t.Fatalf("expected five steps and two hits in a won leg, got %+v", p)
	}
}
