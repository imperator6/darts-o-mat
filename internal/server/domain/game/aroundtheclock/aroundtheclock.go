package aroundtheclock

import (
	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

type Settings struct {
	// Bull adds the bull as the last target after 20.
	Bull bool `json:"bull"`
	// MultiplierSkips lets a double advance two targets and a triple three.
	// Otherwise every hit in the target segment advances one target.
	MultiplierSkips bool `json:"multiplier_skips"`
}

func (s Settings) Validate() error {
	return nil
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	// Target is the number to hit next in the current leg (1-20, or 25 for the bull),
	// 0 once the player has finished.
	Target uint8 `json:"target"`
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
	From   uint8 `json:"from"`   // target at the start of the turn
	Target uint8 `json:"target"` // after this turn, 0 once finished
}

// Play replays the darts of a game and returns the resulting state.
// The players hit 1 to 20 in order, optionally followed by the bull.
// A player who hits the last target wins the leg, see package turn.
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
	goal := 20
	if s.Bull {
		goal++
	}
	rules := targets.Rules{
		Goal: goal, Score: targets.Steps,
		Target: func(pos targets.Position, _ *turn.Turn) targets.Target {
			progress := pos.Steps
			if progress >= goal {
				return targets.Target{}
			}
			if progress == 20 {
				return targets.Target{Number: dartboard.BullNumber}
			}
			return targets.Target{Number: uint8(progress + 1)}
		},
	}
	if s.MultiplierSkips {
		rules.Advance = advanceByMultiplier
	}
	result, err := rules.PlayLog(playerIDs, log)
	if err != nil {
		return State{}, err
	}
	st := State{State: result.State, HitIndex: result.HitIndex, Turns: make([]Turn, len(result.Turns))}
	for _, p := range result.Players {
		st.Players = append(st.Players, PlayerState{PlayerID: p.PlayerID, Record: p.Record, Stats: p.Stats, Target: p.Target.Number})
	}
	for i, v := range result.Turns {
		st.Turns[i] = Turn{HitVisit: v.HitVisit, From: v.From.Number, Target: v.Target.Number}
	}
	return st, nil
}

// Skipping past 20 still leaves the optional bull to be hit separately.
func advanceByMultiplier(progress int, segment dartboard.Segment) int {
	if progress == 20 {
		return progress + 1
	}
	return min(20, progress+segment.Multiplier())
}

func (s State) PlayerCount() int { return len(s.Players) }
func (s State) TurnCount() int   { return len(s.Turns) }

func (s State) TargetPlayer(i int) (int64, targets.Target, targets.Stats) {
	p := s.Players[i]
	return p.PlayerID, targets.Target{Number: p.Target}, p.Stats
}

func (s State) TargetTurn(i int) targets.Turn {
	v := s.Turns[i]
	return targets.Turn{HitVisit: v.HitVisit, From: targets.Target{Number: v.From}, Target: targets.Target{Number: v.Target}}
}
