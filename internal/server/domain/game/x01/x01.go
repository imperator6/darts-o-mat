package x01

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

type OutMode uint8

const (
	_             OutMode = iota
	OutModeSingle         // any dart may finish
	OutModeDouble         // the finishing dart must be a double (including bullseye)
	OutModeMaster         // the finishing dart must be a double or a triple
)

var outModeNames = map[OutMode]string{
	OutModeSingle: "single",
	OutModeDouble: "double",
	OutModeMaster: "master",
}

func (m OutMode) MarshalText() ([]byte, error) {
	name, ok := outModeNames[m]
	if !ok {
		return nil, fmt.Errorf("unknown out mode %d", m)
	}
	return []byte(name), nil
}

func (m *OutMode) UnmarshalText(text []byte) error {
	for mode, name := range outModeNames {
		if name == string(text) {
			*m = mode
			return nil
		}
	}
	return fmt.Errorf("unknown out mode %q, use single, double or master", text)
}

// minFinish is the lowest score that can still be finished.
func (m OutMode) minFinish() uint64 {
	if m == OutModeSingle {
		return 1
	}
	return 2
}

func (m OutMode) finishes(d throw.Dart) bool {
	switch m {
	case OutModeDouble:
		return d.Segment.IsDouble()
	case OutModeMaster:
		return d.Segment.Multiplier() >= 2
	default:
		return true
	}
}

type Settings struct {
	StartScore uint64  `json:"start_score"`
	OutMode    OutMode `json:"out_mode"`
}

func (s Settings) Validate() error {
	if _, ok := outModeNames[s.OutMode]; !ok {
		return errors.New("out_mode must be single, double or master")
	}
	if s.StartScore < s.OutMode.minFinish() {
		return fmt.Errorf("start_score must be at least %d", s.OutMode.minFinish())
	}
	return nil
}

type PlayerState struct {
	PlayerID  int64  `json:"player_id"`
	Remaining uint64 `json:"remaining"` // in the current leg
	turn.Record
	Stats Stats `json:"stats"`
}

// Stats of a player in one game, over all legs. Turns count once they are over:
// after the third dart, a bust or the checkout.
type Stats struct {
	Darts       int     `json:"darts"`
	Points      uint64  `json:"points"`  // scored; busted turns score 0
	Average     float64 `json:"average"` // points per three darts
	HighestTurn uint64  `json:"highest_turn"`
	Turns       Turns   `json:"turns"`
	Checkout    uint64  `json:"checkout"` // points of the highest finishing turn, 0 until finished
}

// TurnScores are the steps turns are counted by: 60+, 100+, 140+, 170+ and 180. A turn
// counts in the highest step it reaches, so 100+ are turns of 100 to 139.
var TurnScores = [...]uint64{60, 100, 140, 170, 180}

// Turns counts the turns per step of TurnScores.
type Turns [len(TurnScores)]int

// Add adds the counts of other turns.
func (t *Turns) Add(o Turns) {
	for i := range t {
		t[i] += o[i]
	}
}

// Of180 is the number of 180s.
func (t Turns) Of180() int { return t[len(t)-1] }

func (s *Stats) addTurn(points uint64) {
	s.HighestTurn = max(s.HighestTurn, points)
	for i := len(TurnScores) - 1; i >= 0; i-- {
		if points >= TurnScores[i] {
			s.Turns[i]++
			break
		}
	}
}

type State struct {
	turn.State
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in progress.
	Turns []Turn `json:"turns"`
}

// Turn is one player's turn of up to three darts.
type Turn struct {
	PlayerID  int64        `json:"player_id"`
	Set       int          `json:"set"`
	Leg       int          `json:"leg"` // in the set
	Round     int          `json:"round"`
	Darts     []throw.Dart `json:"darts"`
	Points    uint64       `json:"points"`    // scored in this turn, 0 when busted
	Remaining uint64       `json:"remaining"` // after this turn
	Bust      bool         `json:"bust"`
	Checkout  bool         `json:"checkout"`
	Complete  bool         `json:"complete"` // false while the player still throws
}

// Play replays the darts of a game and returns the resulting state.
// A bust resets the player to the score at the start of the turn and ends the turn.
// A player who reaches exactly 0 wins the leg, see package turn.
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
	st := State{Turns: []Turn{}}
	for _, id := range playerIDs {
		st.Players = append(st.Players, PlayerState{PlayerID: id, Remaining: s.StartScore})
	}

	t := log.Turn(len(st.Players))
	t.OnLegStart = func() {
		for i := range st.Players {
			st.Players[i].Remaining = s.StartScore
		}
	}
	// At the round limit the lowest rest is ahead.
	t.OnRoundLimit = func() int {
		return t.Leader(func(a, b int) int { return cmp.Compare(st.Players[a].Remaining, st.Players[b].Remaining) })
	}
	var turnStart uint64
	var cur *Turn // the turn being thrown

	err := log.Replay(t, func(i int, d throw.Dart) error {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("dart %d: %w", i+1, err)
		}

		p := &st.Players[t.Player]
		if t.Dart == 0 {
			turnStart = p.Remaining
			st.Turns = append(st.Turns, Turn{PlayerID: p.PlayerID, Set: t.Set, Leg: t.Leg, Round: t.Round})
			cur = &st.Turns[len(st.Turns)-1]
		}
		p.Stats.Darts++
		cur.Darts = append(cur.Darts, d)

		score := d.Score()
		bust := score > p.Remaining ||
			(score == p.Remaining && !s.OutMode.finishes(d)) ||
			(score < p.Remaining && p.Remaining-score < s.OutMode.minFinish())
		if bust {
			p.Stats.Points -= turnStart - p.Remaining // the turn's earlier darts don't count
			p.Remaining = turnStart
			cur.Points, cur.Remaining, cur.Bust = 0, turnStart, true
			t.End()
			return nil
		}

		p.Remaining -= score
		p.Stats.Points += score
		cur.Points, cur.Remaining = turnStart-p.Remaining, p.Remaining
		if p.Remaining == 0 {
			p.Stats.Checkout = max(p.Stats.Checkout, turnStart)
			cur.Checkout = true
			t.Finish()
			return nil
		}
		t.Advance()
		return nil
	})
	if err != nil {
		return State{}, err
	}

	// Only the turn still being thrown is open, also after a turn was cut short by a
	// skip, by its player leaving or by a takeout. Every finished turn counts in its
	// player's stats, with what it scored (0 when busted).
	for i := range st.Turns {
		tr := &st.Turns[i]
		tr.Complete = i < len(st.Turns)-1 || !t.Throwing()
		if tr.Complete {
			st.Players[slices.Index(playerIDs, tr.PlayerID)].Stats.addTurn(tr.Points)
		}
	}

	for i := range st.Players {
		p := &st.Players[i]
		p.Record = t.Records[i]
		if p.Stats.Darts > 0 {
			p.Stats.Average = float64(p.Stats.Points) * 3 / float64(p.Stats.Darts)
		}
	}

	st.State = t.State(playerIDs)
	return st, nil
}
