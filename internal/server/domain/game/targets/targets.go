// Package targets scores games in which players advance by hitting a target.
package targets

import (
	"cmp"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// Target specifies a number and optionally a required segment.
type Target struct {
	Number  uint8             `json:"number"`
	Segment dartboard.Segment `json:"segment"`
}

// Aim chooses a valid representative hit for bots and the quick entry button.
func (t Target) Aim() throw.Dart {
	segment := t.Segment
	if t.Number == dartboard.BullNumber {
		segment = dartboard.Bull
	} else if segment == dartboard.NoSegment {
		segment = dartboard.Single
	}
	return throw.Dart{Number: t.Number, Segment: segment}
}

// Hit reports whether the dart hit the target.
func (t Target) Hit(d throw.Dart) bool {
	if d.Number != t.Number {
		return false
	}
	switch t.Segment {
	case dartboard.NoSegment:
		if t.Number == dartboard.BullNumber {
			return d.Segment.IsBull()
		}
		return d.Segment.IsSingle() || d.Segment == dartboard.Double || d.Segment == dartboard.Triple
	case dartboard.Single:
		return d.Segment.IsSingle()
	default:
		return d.Segment == t.Segment
	}
}

// Stats of a player in one game, over all legs.
type Stats struct {
	Darts   int     `json:"darts"`
	Hits    int     `json:"hits"`     // darts that hit the current target
	HitRate float64 `json:"hit_rate"` // hits per dart, 0 to 1
	byKind  *[dartboard.Bullseye + 1]Counts
}

func (s *Stats) recordAttempt(field Target, hit bool) {
	s.Darts++
	if hit {
		s.Hits++
	}
	if s.byKind != nil {
		count := &s.byKind[field.kind()]
		count.Attempts++
		if hit {
			count.Hits++
		}
	}
}

func (s Stats) CountsByKind() KindCounts {
	if s.byKind == nil {
		return nil
	}
	counts := make(KindCounts)
	for segment, count := range s.byKind {
		if count.Attempts > 0 {
			counts[Kind(dartboard.Segment(segment))] = count
		}
	}
	return counts
}

// Position selects a target independently of the score needed to win.
type Position struct {
	Player int // seat, zero based
	Steps  int // personal steps towards the next target
	Shared int // steps by all players in this leg
}

// Score determines which part of a player's progress wins the leg.
type Score int

const (
	Hits Score = iota
	DistinctTargets
	Steps
	Shanghai
)

type Rules struct {
	Goal   int
	Score  Score
	Target func(Position, *turn.Turn) Target
	// Advance returns the next position after a hit. By default a hit moves one step.
	Advance func(progress int, segment dartboard.Segment) int
}

type Player struct {
	steps    int
	seen     map[Target]bool
	PlayerID int64
	Progress int
	Target   Target
	turn.Record
	Stats Stats
}

type HitVisit struct {
	turn.Visit
	Hits []bool `json:"hits"`
}

// HitMultipliers records the single, double and triple hit in a visit.
func (v HitVisit) HitMultipliers() [4]bool {
	var hit [4]bool
	for i, d := range v.Darts {
		if v.Hits[i] {
			hit[d.Segment.Multiplier()] = true
		}
	}
	return hit
}

type Turn struct {
	HitVisit
	From, Target Target
	Points       int
	Shanghai     bool
}

type Results struct {
	turn.State
	Players []Player
	Turns   []Turn
	HitIndex
}

type HitIndex struct {
	hits map[int64]bool
}

// Hit reports whether the dart with the ID hit the player's target; ok is false for a
// dart that isn't part of a turn (bulling off).
func (s HitIndex) Hit(dartID int64) (hit, ok bool) {
	hit, ok = s.hits[dartID]
	return hit, ok
}

// recordHit returns the steps contributed to a shared target.
func (r Rules) recordHit(p *Player, field Target, d throw.Dart) int {
	before := p.steps
	if r.Advance == nil {
		p.steps++
	} else {
		p.steps = r.Advance(before, d.Segment)
	}
	switch r.Score {
	case Hits:
		p.Progress++
	case Steps:
		p.Progress = p.steps
	case Shanghai:
		p.Progress += int(d.Score())
	case DistinctTargets:
		if p.seen == nil {
			p.seen = make(map[Target]bool)
		}
		p.seen[field] = true
		p.Progress = len(p.seen)
	}
	return p.steps - before
}

func (r Rules) PlayLog(playerIDs []int64, log turn.Log) (Results, error) {
	st := Results{HitIndex: HitIndex{hits: make(map[int64]bool)}}
	for _, id := range playerIDs {
		p := Player{PlayerID: id}
		if log.CountTargetAttempts {
			p.Stats.byKind = new([dartboard.Bullseye + 1]Counts)
		}
		st.Players = append(st.Players, p)
	}
	t := log.Turn(len(st.Players))
	shared := 0
	target := func(i int) Target {
		return r.Target(Position{Player: i, Steps: st.Players[i].steps, Shared: shared}, t)
	}
	t.OnLegStart = func() {
		shared = 0
		for i := range st.Players {
			st.Players[i].Progress = 0
			st.Players[i].steps = 0
			clear(st.Players[i].seen)
		}
	}
	t.OnRoundLimit = func() int {
		return t.Leader(func(a, b int) int {
			return cmp.Compare(st.Players[b].Progress, st.Players[a].Progress)
		})
	}
	err := log.Replay(t, func(d throw.Dart) {
		p := &st.Players[t.Player]
		cur := turn.RecordDart(t, &st.Turns, p.PlayerID, d)
		if t.Dart == 0 {
			field := target(t.Player)
			cur.From, cur.Target = field, field
		}
		hit := cur.Target.Hit(d)
		cur.Hits = append(cur.Hits, hit)
		st.hits[d.ID] = hit
		p.Stats.recordAttempt(cur.Target, hit)
		if hit {
			shared += r.recordHit(p, cur.Target, d)
			cur.Target = target(t.Player)
			if r.Score == Shanghai {
				cur.Points += int(d.Score())
				if len(cur.Darts) == turn.DartsPerTurn {
					multipliers := cur.HitMultipliers()
					cur.Shanghai = multipliers[1] && multipliers[2] && multipliers[3]
				}
				if cur.Shanghai {
					t.Finish()
					return
				}
			} else if p.Progress >= r.Goal {
				t.Finish()
				return
			}
		}
		t.Advance()
	})
	if err != nil {
		return Results{}, err
	}
	for i := range st.Players {
		p := &st.Players[i]
		p.Target = target(i)
		p.Record = t.Records[i]
		if p.Stats.Darts > 0 {
			p.Stats.HitRate = float64(p.Stats.Hits) / float64(p.Stats.Darts)
		}
	}

	st.State = t.State(playerIDs)
	return st, nil
}
