// Package segmenttraining scores shared or personal training targets.
package segmenttraining

import (
	"errors"
	"fmt"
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
	FinishSequence  bool   `json:"finish_sequence,omitempty" ant:"default=false"`
	Shanghai        bool   `json:"shanghai,omitempty" ant:"default=false"`
	MultiplierSkips bool   `json:"multiplier_skips,omitempty" ant:"default=false"`

	Inner  bool `json:"inner"`
	Outer  bool `json:"outer"`
	Single bool `json:"single"`
	Double bool `json:"double"`
	Triple bool `json:"triple"`
	Any    bool `json:"any"`
	Hits   int  `json:"hits"`
}

// ClockSettings is the Around the Clock preset for a new training game.
func ClockSettings() Settings {
	return Settings{Any: true, Bull: true, Order: Ascending, Personal: true, AfterHits: 1, FinishSequence: true}
}

// IsClock includes both bull and skip options, but excludes custom ranges and extra fields.
func (s Settings) IsClock() bool {
	return s.FinishSequence && s.Start() == 1 && s.End() == 20 && s.Any && len(s.Segments()) == 1
}

func ShanghaiSettings() Settings {
	return Settings{Shanghai: true}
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
	if s.WholeNumberTargets() {
		segments = append(segments, dartboard.NoSegment)
	}
	return segments
}

// Custom reports whether the advanced options should open on the start form.
func (s Settings) Custom() bool {
	return s.Start() != 1 || s.End() != 20 || s.Order != "" || s.Personal || s.AfterHits != 0 || s.Bull || !s.HasHitGoal()
}

func (s Settings) HasHitGoal() bool { return !s.AllTargets && !s.FinishSequence && !s.Shanghai }

func (s Settings) WholeNumberTargets() bool { return s.Any || s.Shanghai }

func (s Settings) TargetOrder() string {
	if s.Shanghai {
		return Ascending
	}
	return s.Order
}

// CanFinishSequence reports whether each player advances along an ascending sequence
// on each hit, with the optional bull at the end.
func (s Settings) CanFinishSequence() bool {
	return s.Order == Ascending && s.Personal && s.AfterHits == 1
}

// CanSkip excludes rules where a skip would have no effect or could make
// a required target unreachable, e.g. only doubles in an even-length cycle.
func (s Settings) CanSkip() bool {
	if s.Shanghai {
		return false
	}
	if s.FinishSequence {
		return s.CanFinishSequence() && !s.AllTargets
	}
	return s.AfterHits > 0 && !s.AllTargets
}

var (
	ErrRange          = errors.New("invalid training number range")
	ErrNoTarget       = errors.New("at least one target must be enabled")
	ErrFinishSequence = errors.New("finishing the sequence requires personal ascending targets, one hit per change, and no all-target goal")
	ErrShanghai       = errors.New("Shanghai requires a shared ascending sequence of whole numbers, one per round")
)

func (s Settings) Validate() error {
	if s.First < 0 || s.Last < 0 || s.First > 20 || s.Last > 20 || s.Start() > s.End() {
		return ErrRange
	}
	if s.Order != "" && s.Order != Ascending && s.Order != Descending {
		return errors.New("unknown training order")
	}
	if s.Shanghai && (s.Order == Descending || s.Bull || s.Personal || s.AfterHits != 0 ||
		s.Inner || s.Outer || s.Single || s.Double || s.Triple ||
		s.AllTargets || s.FinishSequence || s.MultiplierSkips || s.Hits != 0) {
		return ErrShanghai
	}
	if s.FinishSequence && (!s.CanFinishSequence() || s.AllTargets) {
		return ErrFinishSequence
	}
	if s.AfterHits < 0 || s.AfterHits > MaxHits || (s.MultiplierSkips && !s.CanSkip()) {
		return errors.New("invalid target change")
	}
	if len(s.Segments()) == 0 && !s.Bull {
		return ErrNoTarget
	}
	if s.Hits < 0 || s.Hits > MaxHits || (s.HasHitGoal() && s.Hits < MinHits) {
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

// RoundLimit caps a Shanghai leg at the number of targets in the sequence.
func (s Settings) RoundLimit(limit int) int {
	if limit == 0 {
		limit = turn.RoundLimit
	}
	if s.Shanghai {
		return min(limit, s.End()-s.Start()+1)
	}
	return limit
}

func (s Settings) Goal() int {
	if s.Shanghai {
		return 0
	}
	if s.HasHitGoal() {
		return s.Hits
	}
	return s.goalForFields(s.fields())
}

func (s Settings) goalForFields(fields []Target) int {
	if !s.HasHitGoal() {
		return len(fields)
	}
	return s.Hits
}

func (s Settings) fields() []Target {
	fields := targets.Fields(s.Start(), s.End(), s.Segments(), s.Bull)
	if s.TargetOrder() == Descending {
		slices.Reverse(fields)
	}
	return fields
}

func (s Settings) selector(gameID int64, fields []Target) func(targets.Position, *turn.Turn) Target {
	sequence := targets.Sequence{
		Fields: fields, Personal: s.Personal, StepsPerChange: s.AfterHits,
		HideDuringBullOff: true, StopAtEnd: s.FinishSequence,
	}
	if s.TargetOrder() == "" {
		sequence.Order = targets.RandomDraw
		if s.AllTargets {
			sequence.Order = targets.ShuffledCycle
		}
	}
	return sequence.Selector(gameID)
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	// Target is the next field to hit, or zero during the bull-off or after finishing a sequence.
	Target Target `json:"target"`
	// Hits is the progress towards the leg's goal (hits, distinct targets or steps).
	Hits   int `json:"hits"`
	Points int `json:"points,omitzero"`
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
	From     Target `json:"from,omitzero"`
	Target   Target `json:"target"`
	Points   int    `json:"points,omitzero"`
	Shanghai bool   `json:"shanghai,omitempty"`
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
	switch {
	case s.Shanghai:
		rules.Score = targets.Shanghai
		log.RoundLimit = s.RoundLimit(log.RoundLimit)
	case s.FinishSequence:
		rules.Score = targets.Steps
	case s.AllTargets:
		rules.Score = targets.DistinctTargets
	}
	if s.MultiplierSkips {
		if s.FinishSequence {
			rules.Advance = targets.MultiplierAdvance(len(fields), s.Bull)
		} else {
			rules.Advance = func(progress int, segment dartboard.Segment) int {
				return progress + segment.Multiplier()
			}
		}
	}
	result, err := rules.PlayLog(playerIDs, log)
	if err != nil {
		return State{}, err
	}
	st := State{State: result.State, HitIndex: result.HitIndex, Turns: make([]Turn, len(result.Turns))}
	for _, p := range result.Players {
		player := PlayerState{PlayerID: p.PlayerID, Record: p.Record, Stats: p.Stats, Target: p.Target}
		if s.Shanghai {
			player.Points = p.Progress
		} else {
			player.Hits = p.Progress
		}
		st.Players = append(st.Players, player)
	}
	for i, v := range result.Turns {
		st.Turns[i] = Turn{HitVisit: v.HitVisit, Target: v.Target, Points: v.Points, Shanghai: v.Shanghai}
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
