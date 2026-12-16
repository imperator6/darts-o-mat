// Package targets scores games in which players advance by hitting a target.
package targets

import (
	"cmp"
	"fmt"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// Target specifies a number and optionally a required segment.
type Target struct {
	Number  uint8             `json:"number"`
	Segment dartboard.Segment `json:"segment"`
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
}

// Rules describe progress within a leg. A hit always counts once in the
// statistics, even when it advances several steps towards the goal.
type Rules struct {
	Goal   int
	Target func(progress int, t *turn.Turn) Target
	// Advance overrides the usual one step per hit.
	Advance func(progress int, segment dartboard.Segment) int
}

type Player struct {
	PlayerID int64
	Progress int
	Target   Target
	turn.Record
	Stats Stats
}

type Visit struct {
	PlayerID int64        `json:"player_id"`
	Set      int          `json:"set"`
	Leg      int          `json:"leg"` // in the set
	Round    int          `json:"round"`
	Darts    []throw.Dart `json:"darts"`
	Hits     []bool       `json:"hits"` // per dart: whether it hit the target at that moment
	Complete bool         `json:"complete"`
}

type Turn struct {
	Visit
	From, Target Target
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

func (r Rules) PlayLog(playerIDs []int64, log turn.Log) (Results, error) {
	st := Results{HitIndex: HitIndex{hits: make(map[int64]bool)}}
	for _, id := range playerIDs {
		st.Players = append(st.Players, Player{PlayerID: id})
	}
	t := log.Turn(len(st.Players))
	t.OnLegStart = func() {
		for i := range st.Players {
			st.Players[i].Progress = 0
		}
	}
	t.OnRoundLimit = func() int {
		return t.Leader(func(a, b int) int {
			return cmp.Compare(st.Players[b].Progress, st.Players[a].Progress)
		})
	}
	var cur *Turn
	err := log.Replay(t, func(i int, d throw.Dart) error {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("dart %d: %w", i+1, err)
		}
		p := &st.Players[t.Player]
		if t.Dart == 0 {
			field := r.Target(p.Progress, t)
			st.Turns = append(st.Turns, Turn{
				Visit: Visit{PlayerID: p.PlayerID, Set: t.Set, Leg: t.Leg, Round: t.Round},
				From:  field, Target: field,
			})
			cur = &st.Turns[len(st.Turns)-1]
		}
		hit := cur.Target.Hit(d)
		cur.Darts = append(cur.Darts, d)
		cur.Hits = append(cur.Hits, hit)
		st.hits[d.ID] = hit
		p.Stats.Darts++
		if hit {
			p.Stats.Hits++
			if r.Advance == nil {
				p.Progress++
			} else {
				p.Progress = r.Advance(p.Progress, d.Segment)
			}
			cur.Target = r.Target(p.Progress, t)
			if p.Progress >= r.Goal {
				t.Finish()
				return nil
			}
		}
		t.Advance()
		return nil
	})
	if err != nil {
		return Results{}, err
	}
	// Only the turn still being thrown is open, also after a turn was cut short by a
	// skip, by its player leaving or by a takeout.
	for i := range st.Turns {
		st.Turns[i].Complete = i < len(st.Turns)-1 || !t.Throwing()
	}

	for i := range st.Players {
		p := &st.Players[i]
		p.Target = r.Target(p.Progress, t)
		p.Record = t.Records[i]
		if p.Stats.Darts > 0 {
			p.Stats.HitRate = float64(p.Stats.Hits) / float64(p.Stats.Darts)
		}
	}

	st.State = t.State(playerIDs)
	return st, nil
}
