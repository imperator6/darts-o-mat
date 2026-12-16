package segmenttraining

import (
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// Aim returns the field the bot aims at with its next dart: the target of the current
// turn.
func Aim(_ Settings, st State, playerID int64) throw.Dart {
	p, _ := st.Player(playerID)
	return throw.Dart{Number: p.Target.Number, Segment: p.Target.Segment}
}
