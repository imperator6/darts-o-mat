package targets

import (
	"encoding/binary"
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
)

// MultiplierAdvance moves by the dart's multiplier, stopping before a mandatory
// final field. A hit on that field advances exactly one step.
func MultiplierAdvance(length int, mandatoryLast bool) func(int, dartboard.Segment) int {
	limit := length
	if mandatoryLast {
		limit--
	}
	return func(progress int, segment dartboard.Segment) int {
		if progress == limit && mandatoryLast {
			return length
		}
		return min(limit, progress+segment.Multiplier())
	}
}

// Fields lists the given numbers for each segment, followed by the bull if enabled.
func Fields(first, last int, segments []dartboard.Segment, bull bool) []Target {
	fields := make([]Target, 0, len(segments)*(last-first+1)+1)
	for _, segment := range segments {
		for n := first; n <= last; n++ {
			fields = append(fields, Target{Number: uint8(n), Segment: segment})
		}
	}
	if bull {
		fields = append(fields, Target{Number: dartboard.BullNumber})
	}
	return fields
}

type Order int

const (
	InOrder Order = iota
	RandomDraw
	ShuffledCycle
)

// Sequence selects the next field from a non-empty pool.
type Sequence struct {
	Fields            []Target
	Order             Order
	Personal          bool
	StepsPerChange    int  // zero changes the target each round
	StopAtEnd         bool // an ordered sequence ends rather than starting over
	HideDuringBullOff bool
}

// Selector keeps the order reproducible across replays and caches a shuffle for one leg.
func (s Sequence) Selector(gameID int64) func(Position, *turn.Turn) Target {
	var shuffle struct {
		fields   []Target
		set, leg int
	}
	return func(pos Position, t *turn.Turn) Target {
		if s.HideDuringBullOff && t.BullingOff() {
			return Target{}
		}
		index := t.Round - 1
		if s.StepsPerChange > 0 {
			steps := pos.Shared
			if s.Personal {
				steps = pos.Steps
			}
			index = steps / s.StepsPerChange
		}
		// Personal round targets and random draws are offset by seat.
		if s.Personal && (s.StepsPerChange == 0 || s.Order != InOrder) {
			index += pos.Player
		}
		switch s.Order {
		case RandomDraw:
			draw := seed(gameID, t.Set, t.Leg, index+1)
			return s.Fields[draw%uint64(len(s.Fields))]
		case ShuffledCycle:
			if shuffle.set != t.Set || shuffle.leg != t.Leg {
				shuffle.fields = slices.Clone(s.Fields)
				rng := rand.New(rand.NewPCG(uint64(gameID), seed(gameID, t.Set, t.Leg, 0)))
				rng.Shuffle(len(shuffle.fields), func(i, j int) {
					shuffle.fields[i], shuffle.fields[j] = shuffle.fields[j], shuffle.fields[i]
				})
				shuffle.set, shuffle.leg = t.Set, t.Leg
			}
			return shuffle.fields[index%len(shuffle.fields)]
		default:
			if s.StopAtEnd {
				if index >= len(s.Fields) {
					return Target{}
				}
				return s.Fields[index]
			}
			return s.Fields[index%len(s.Fields)]
		}
	}
}

func seed(gameID int64, set, leg, draw int) uint64 {
	h := fnv.New64a()
	var buf [8]byte
	write := func(v int64) {
		binary.LittleEndian.PutUint64(buf[:], uint64(v))
		_, _ = h.Write(buf[:])
	}
	write(gameID)
	write(int64(set))
	write(int64(leg))
	write(int64(draw))
	return h.Sum64()
}
