package segmenttraining

import (
	"cmp"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// Aim returns the field the bot aims at with its next dart: the target of the current
// turn.
func Aim(_ Settings, st State, playerID int64) throw.Dart {
	p, _ := st.Player(playerID)
	return throw.Dart{Number: p.Target.Number, Segment: cmp.Or(p.Target.Segment, dartboard.Single)}
}
