// Package segmenttraining is the game mode Segment training: each round a shared field is
// drawn from the enabled segment types on the numbers 1 to 20, and the player who first
// hits the target the configured number of times wins the leg.
package segmenttraining

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/fnv"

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

type Target = targets.Target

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

type Stats = targets.Stats

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in progress.
	Turns            []Turn `json:"turns"`
	targets.HitIndex `json:"-"`
}

type Turn struct {
	targets.Visit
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
	segments := s.Segments()
	rules := targets.Rules{
		Goal: s.Hits,
		Target: func(_ int, t *turn.Turn) Target {
			if t.BullingOff() {
				return Target{}
			}
			return drawTarget(segments, log.GameID, t.Set, t.Leg, t.Round)
		},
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
		st.Turns[i] = Turn{Visit: v.Visit, Target: v.Target}
	}
	return st, nil
}
