// Package segmenttraining is the game mode Segment training: each round a shared field is
// drawn from the enabled segment types on the numbers 1 to 20, and the player who first
// hits the target the configured number of times wins the leg.
package segmenttraining

import (
	"cmp"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// MinHits and MaxHits are the limits of hits to win a leg; DefaultHits is the start
// form's default.
const (
	MinHits     = 1
	MaxHits     = 100
	DefaultHits = 20
)

// Settings are the rules of segment training: which segment types may be drawn as target
// and how many hits win a leg.
type Settings struct {
	Inner  bool `json:"inner"`
	Outer  bool `json:"outer"`
	Single bool `json:"single"`
	Double bool `json:"double"`
	Triple bool `json:"triple"`
	Any    bool `json:"any"`
	Hits   int  `json:"hits"`
}

// Segments returns the enabled segment types in a fixed order.
func (s Settings) Segments() []dartboard.Segment {
	var segments []dartboard.Segment
	if s.Inner {
		segments = append(segments, dartboard.Inner)
	}
	if s.Outer {
		segments = append(segments, dartboard.Outer)
	}
	if s.Single {
		segments = append(segments, dartboard.Single)
	}
	if s.Double {
		segments = append(segments, dartboard.Double)
	}
	if s.Triple {
		segments = append(segments, dartboard.Triple)
	}
	if s.Any {
		segments = append(segments, dartboard.NoSegment)
	}
	return segments
}

func (s Settings) Validate() error {
	if len(s.Segments()) == 0 {
		return errors.New("at least one segment type must be enabled")
	}
	if s.Hits < MinHits || s.Hits > MaxHits {
		return fmt.Errorf("hits must be between %d and %d", MinHits, MaxHits)
	}
	return nil
}

// Target is the field drawn for a round: never a bull, a segment type that is enabled and
// a number from 1 to 20. NoSegment means the entire number is the target.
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
		return d.Segment.IsSingle() || d.Segment == dartboard.Double || d.Segment == dartboard.Triple
	case dartboard.Single:
		return d.Segment.IsSingle()
	default:
		return d.Segment == t.Segment
	}
}

// drawTarget draws the shared target deterministically from the game and round so
// that replaying the same log gives the same target every time.
func drawTarget(segments []dartboard.Segment, gameID int64, set, leg, round int) Target {
	h := fnv.New64a()
	var buf [8]byte
	write := func(v int64) {
		binary.LittleEndian.PutUint64(buf[:], uint64(v))
		_, _ = h.Write(buf[:])
	}
	write(gameID)
	write(int64(set))
	write(int64(leg))
	write(int64(round))
	index := int(h.Sum64() % uint64(len(segments)*20))
	return Target{Number: uint8(index%20 + 1), Segment: segments[index/20]}
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	// Target is shared by all players in the round and zero during the bull-off.
	Target Target `json:"target"`
	// Hits are the target hits in the current leg.
	Hits int `json:"hits"`
	turn.Record
	Stats Stats `json:"stats"`
}

// Stats of a player in one game, over all legs.
type Stats struct {
	Darts   int     `json:"darts"`
	Hits    int     `json:"hits"`
	HitRate float64 `json:"hit_rate"`
}

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in progress.
	Turns []Turn `json:"turns"`
	// hits is whether each dart of the turns hit the target, by the dart's ID (see Hit).
	hits map[int64]bool
}

// Hit reports whether the dart with the ID hit the target of its turn; ok is false for a
// dart that isn't part of a turn (bulling off).
func (s State) Hit(dartID int64) (hit, ok bool) {
	hit, ok = s.hits[dartID]
	return hit, ok
}

// Turn is one player's turn of up to three darts.
type Turn struct {
	PlayerID int64        `json:"player_id"`
	Set      int          `json:"set"`
	Leg      int          `json:"leg"` // in the set
	Round    int          `json:"round"`
	Darts    []throw.Dart `json:"darts"`
	Hits     []bool       `json:"hits"` // per dart: whether it hit the target
	Target   Target       `json:"target"`
	Complete bool         `json:"complete"`
}

// Play replays the darts of a game and returns the resulting state.
func Play(s Settings, playerIDs []int64, darts []throw.Dart) (State, error) {
	return PlayLog(s, playerIDs, turn.Log{Entries: darts})
}

// Player returns the state of a player of the game.
func (s State) Player(id int64) (PlayerState, bool) {
	for _, p := range s.Players {
		if p.PlayerID == id {
			return p, true
		}
	}
	return PlayerState{}, false
}

// PlayLog replays a game's log of darts and takeouts, see Play.
func PlayLog(s Settings, playerIDs []int64, log turn.Log) (State, error) {
	if err := s.Validate(); err != nil {
		return State{}, err
	}
	segments := s.Segments()
	st := State{Turns: []Turn{}, hits: map[int64]bool{}}
	for _, id := range playerIDs {
		st.Players = append(st.Players, PlayerState{PlayerID: id})
	}

	t := log.Turn(len(st.Players))
	t.OnLegStart = func() {
		for i := range st.Players {
			st.Players[i].Hits = 0
		}
	}
	t.OnRoundLimit = func() int {
		return t.Leader(func(a, b int) int { return cmp.Compare(st.Players[b].Hits, st.Players[a].Hits) })
	}
	var cur *Turn // the turn being thrown

	err := log.Replay(t, func(i int, d throw.Dart) error {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("dart %d: %w", i+1, err)
		}

		p := &st.Players[t.Player]
		if t.Dart == 0 {
			target := drawTarget(segments, log.GameID, t.Set, t.Leg, t.Round)
			st.Turns = append(st.Turns, Turn{PlayerID: p.PlayerID, Set: t.Set, Leg: t.Leg, Round: t.Round, Target: target})
			cur = &st.Turns[len(st.Turns)-1]
		}
		p.Stats.Darts++
		hit := cur.Target.Hit(d)
		cur.Darts, cur.Hits = append(cur.Darts, d), append(cur.Hits, hit)
		st.hits[d.ID] = hit
		if hit {
			p.Hits++
			p.Stats.Hits++
			if p.Hits >= s.Hits {
				t.Finish()
				return nil
			}
		}
		t.Advance()
		return nil
	})
	if err != nil {
		return State{}, err
	}

	// Only the turn still being thrown is open, also after a turn was cut short by a
	// skip or by its player leaving.
	for i := range st.Turns {
		st.Turns[i].Complete = i < len(st.Turns)-1 || !t.Throwing()
	}

	// Show the same field on every card, even before the first dart of a round.
	var target Target
	if !t.BullingOff() {
		target = drawTarget(segments, log.GameID, t.Set, t.Leg, t.Round)
	}
	for i := range st.Players {
		p := &st.Players[i]
		p.Target = target
		p.Record = t.Records[i]
		if p.Stats.Darts > 0 {
			p.Stats.HitRate = float64(p.Stats.Hits) / float64(p.Stats.Darts)
		}
	}

	st.State = t.State(playerIDs)
	return st, nil
}
