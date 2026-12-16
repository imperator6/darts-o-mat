// Package segmenttraining scores shared or personal training targets.
package segmenttraining

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"slices"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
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
	First           int    `json:"first,omitempty" ant:"default=0"`
	Last            int    `json:"last,omitempty" ant:"default=0"`
	Order           string `json:"order,omitempty" ant:"default=''"`
	Personal        bool   `json:"personal,omitempty" ant:"default=false"`
	AfterHits       int    `json:"after_hits,omitempty" ant:"default=0"`
	Bull            bool   `json:"bull,omitempty" ant:"default=false"`
	AllTargets      bool   `json:"all_targets,omitempty" ant:"default=false"`
	MultiplierSkips bool   `json:"multiplier_skips,omitempty" ant:"default=false"`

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

// Custom reports whether the advanced options should open on the start form.
func (s Settings) Custom() bool {
	return s.Start() != 1 || s.End() != 20 || s.Order != "" || s.Personal || s.AfterHits != 0 || s.Bull || s.AllTargets
}

// CanSkip excludes rules where a skip would have no effect or could make
// a required target unreachable, e.g. only doubles in an even-length cycle.
func (s Settings) CanSkip() bool { return s.AfterHits > 0 && !s.AllTargets }

var (
	ErrRange    = errors.New("invalid training number range")
	ErrNoTarget = errors.New("at least one target must be enabled")
)

func (s Settings) Validate() error {
	if s.First < 0 || s.Last < 0 || s.First > 20 || s.Last > 20 || s.Start() > s.End() {
		return ErrRange
	}
	if s.Order != "" && s.Order != Ascending && s.Order != Descending {
		return errors.New("unknown training order")
	}
	if s.AfterHits < 0 || s.AfterHits > MaxHits || (s.MultiplierSkips && !s.CanSkip()) {
		return errors.New("invalid target change")
	}
	if len(s.Segments()) == 0 && !s.Bull {
		return ErrNoTarget
	}
	if s.Hits < 0 || s.Hits > MaxHits || (!s.AllTargets && s.Hits < MinHits) {
		return fmt.Errorf("hits must be between %d and %d", MinHits, MaxHits)
	}
	return nil
}

type Target = targets.Target

const (
	Ascending  = "ascending"
	Descending = "descending"
)

// Zero values preserve the original 1–20 range for saved games.
func (s Settings) Start() int {
	if s.First == 0 {
		return 1
	}
	return s.First
}

func (s Settings) End() int {
	if s.Last == 0 {
		return 20
	}
	return s.Last
}

func (s Settings) Goal() int {
	if !s.AllTargets {
		return s.Hits
	}
	return s.goalForFields(s.fields())
}

func (s Settings) goalForFields(fields []Target) int {
	if s.AllTargets {
		return len(fields)
	}
	return s.Hits
}

func (s Settings) fields() []Target {
	segments := s.Segments()
	fields := make([]Target, 0, len(segments)*(s.End()-s.Start()+1)+1)
	for _, segment := range segments {
		for n := s.Start(); n <= s.End(); n++ {
			fields = append(fields, Target{Number: uint8(n), Segment: segment})
		}
	}
	if s.Bull {
		fields = append(fields, Target{Number: dartboard.BullNumber})
	}
	if s.Order == Descending {
		slices.Reverse(fields)
	}
	return fields
}

// seed keeps the draw reproducible after undo, replays and server restarts.
func seed(gameID int64, set, leg, round int) uint64 {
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
	return h.Sum64()
}

// selector builds one sequence for a replay. In an all-target game a shuffled
// cycle guarantees every field comes up before any field repeats.
func (s Settings) selector(gameID int64, fields []Target) func(targets.Position, *turn.Turn) Target {
	var shuffled []Target
	var lastSet, lastLeg int
	return func(pos targets.Position, t *turn.Turn) Target {
		if t.BullingOff() {
			return Target{}
		}
		index := t.Round - 1
		if s.AfterHits > 0 {
			steps := pos.Shared
			if s.Personal {
				steps = pos.Steps
			}
			index = steps / s.AfterHits
		}
		if s.Personal && (s.AfterHits == 0 || s.Order == "") {
			index += pos.Player
		}
		if s.Order != "" {
			return fields[index%len(fields)]
		}
		if !s.AllTargets {
			draw := seed(gameID, t.Set, t.Leg, index+1)
			return fields[draw%uint64(len(fields))]
		}
		if lastSet != t.Set || lastLeg != t.Leg {
			shuffled = slices.Clone(fields)
			rng := rand.New(rand.NewPCG(uint64(gameID), seed(gameID, t.Set, t.Leg, 0)))
			rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
			lastSet, lastLeg = t.Set, t.Leg
		}
		return shuffled[index%len(shuffled)]
	}
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	// Target is the next field to hit, or zero during the bull-off.
	Target Target `json:"target"`
	// Hits are the target hits in the current leg.
	Hits int `json:"hits"`
	turn.Record
	Stats Stats `json:"stats"`
}

type Stats = targets.Stats

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in progress.
	Turns            []Turn `json:"turns"`
	targets.HitIndex `json:"-"`
}

type Turn struct {
	targets.HitVisit
	From   Target `json:"from,omitzero"`
	Target Target `json:"target"`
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
	fields := s.fields()
	rules := targets.Rules{Goal: s.goalForFields(fields), Target: s.selector(log.GameID, fields)}
	if s.AllTargets {
		rules.Score = targets.DistinctTargets
	}
	if s.MultiplierSkips {
		rules.Advance = func(progress int, segment dartboard.Segment) int {
			return progress + segment.Multiplier()
		}
	}
	result, err := rules.PlayLog(playerIDs, log)
	if err != nil {
		return State{}, err
	}
	st := State{State: result.State, HitIndex: result.HitIndex, Turns: make([]Turn, len(result.Turns))}
	for _, p := range result.Players {
		st.Players = append(st.Players, PlayerState{PlayerID: p.PlayerID, Record: p.Record, Stats: p.Stats, Target: p.Target, Hits: p.Progress})
	}
	for i, v := range result.Turns {
		st.Turns[i] = Turn{HitVisit: v.HitVisit, Target: v.Target}
		if v.From != v.Target {
			st.Turns[i].From = v.From
		}
	}
	return st, nil
}

func (s State) PlayerCount() int { return len(s.Players) }
func (s State) TurnCount() int   { return len(s.Turns) }

func (s State) TargetPlayer(i int) (int64, targets.Target, targets.Stats) {
	p := s.Players[i]
	return p.PlayerID, p.Target, p.Stats
}

func (s State) TargetTurn(i int) targets.Turn {
	v := s.Turns[i]
	return targets.Turn(v)
}
