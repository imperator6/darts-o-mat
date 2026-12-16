package segmenttraining

import (
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestAim(t *testing.T) {
	t.Parallel()
	for _, target := range []Target{
		{Number: 1, Segment: dartboard.Inner},
		{Number: 20, Segment: dartboard.Double},
		{Number: 19, Segment: dartboard.Triple},
		{Number: 3, Segment: dartboard.Outer},
	} {
		st := State{Players: []PlayerState{{PlayerID: 1, Target: target}}}
		got := Aim(Settings{Inner: true, Hits: DefaultHits}, st, 1)
		want := throw.Dart{Number: target.Number, Segment: target.Segment}
		if got != want {
			t.Errorf("aim for %v = %v, want %v", target, got, want)
		}
	}
}
