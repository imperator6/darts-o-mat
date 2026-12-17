package segmenttraining

import (
	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// Aim returns the field the bot aims at with its next dart: the target of the current
// turn.
func Aim(s Settings, st State, playerID int64) throw.Dart {
	p, _ := st.Player(playerID)
	aim := p.Target.Aim()
	if !s.Shanghai || aim.Number == 0 {
		return aim
	}
	aim.Segment = dartboard.Triple
	if st.DartsInTurn == 0 || len(st.Turns) == 0 {
		return aim
	}
	visit := st.Turns[len(st.Turns)-1]
	if visit.PlayerID != playerID || visit.Complete {
		return aim
	}
	hit := visit.HitMultipliers()
	distinct := 0
	for _, matched := range hit[1:] {
		if matched {
			distinct++
		}
	}
	if distinct == len(visit.Darts) {
		// A Shanghai is still possible. Aim at the highest missing multiplier.
		for _, segment := range []dartboard.Segment{dartboard.Triple, dartboard.Double, dartboard.Single} {
			if !hit[segment.Multiplier()] {
				aim.Segment = segment
				break
			}
		}
	}
	return aim
}
