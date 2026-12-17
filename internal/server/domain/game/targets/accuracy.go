package targets

import "github.com/sj14/darts-o-mat/internal/common/dartboard"

// KindCounts groups attempts by what the player was aiming at, without the number.
type KindCounts map[string]Counts

type Counts struct {
	Hits     int `json:"hits"`
	Attempts int `json:"attempts"`
}

func (c Counts) HitRate() float64 {
	if c.Attempts == 0 {
		return 0
	}
	return float64(c.Hits) / float64(c.Attempts)
}

// Kind names the target type in statistics. The bull is distinct from a whole number.
func Kind(segment dartboard.Segment) string {
	if segment == dartboard.NoSegment {
		return "any"
	}
	return segment.String()
}

func (t Target) kind() dartboard.Segment {
	if t.Number == dartboard.BullNumber && t.Segment == dartboard.NoSegment {
		return dartboard.Bull
	}
	return t.Segment
}

func (c KindCounts) Add(other KindCounts) {
	for kind, count := range other {
		total := c[kind]
		total.Hits += count.Hits
		total.Attempts += count.Attempts
		c[kind] = total
	}
}
