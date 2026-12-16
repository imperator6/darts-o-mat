// Package cricket is the game mode Cricket: the players close the numbers 15 to 20 (or
// 10 to 20, see Settings.FromTen) and the bull by hitting each of them three times;
// further hits on a number score while an opponent hasn't closed it yet.
package cricket

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// MarksToClose is how many marks close a number: a single counts one, a double two and
// a triple three; the bull one and the bullseye two.
const MarksToClose = 3

// Variant is who gets the points of a number that is still open.
type Variant uint8

const (
	_                Variant = iota
	VariantStandard          // the thrower scores, the most points win
	VariantCutThroat         // the opponents who haven't closed the number get them, the fewest points win
)

var variantNames = map[Variant]string{
	VariantStandard:  "standard",
	VariantCutThroat: "cut-throat",
}

func (v Variant) MarshalText() ([]byte, error) {
	name, ok := variantNames[v]
	if !ok {
		return nil, fmt.Errorf("unknown variant %d", v)
	}
	return []byte(name), nil
}

func (v *Variant) UnmarshalText(text []byte) error {
	for variant, name := range variantNames {
		if name == string(text) {
			*v = variant
			return nil
		}
	}
	return fmt.Errorf("unknown variant %q, use standard or cut-throat", text)
}

type Settings struct {
	Variant Variant `json:"variant"`
	// FromTen plays the numbers 10 to 20 instead of 15 to 20, known as "Tactics".
	FromTen bool `ant:"default=false" json:"from_ten"`
}

// Targets returns the numbers of the game, in the order a scoreboard shows them: from the
// 20 down to the 15 (or the 10), then the bull.
func (s Settings) Targets() []uint8 {
	lowest := uint8(15)
	if s.FromTen {
		lowest = 10
	}
	var targets []uint8
	for n := uint8(20); n >= lowest; n-- {
		targets = append(targets, n)
	}
	return append(targets, dartboard.BullNumber)
}

func (s Settings) Validate() error {
	if _, ok := variantNames[s.Variant]; !ok {
		return errors.New("variant must be standard or cut-throat")
	}
	return nil
}

type PlayerState struct {
	PlayerID int64 `json:"player_id"`
	// Marks per number of State.Targets in the current leg, 0 to MarksToClose.
	Marks  []int `json:"marks"`
	Points int   `json:"points"` // in the current leg
	turn.Record
	Stats Stats `json:"stats"`
}

// totalMarks is the player's marks on all numbers together.
func (p PlayerState) totalMarks() int {
	n := 0
	for _, m := range p.Marks {
		n += m
	}
	return n
}

// Closed reports whether the player has closed every number.
func (p PlayerState) Closed() bool {
	for _, m := range p.Marks {
		if m < MarksToClose {
			return false
		}
	}
	return true
}

// Stats of a player in one game, over all legs.
type Stats struct {
	Darts int `json:"darts"`
	// Marks counts the marks that closed a number or scored; marks on a number everybody
	// has closed count nothing.
	Marks int     `json:"marks"`
	MPR   float64 `json:"mpr"` // marks per round of three darts
}

type State struct {
	turn.State
	Variant Variant `json:"variant"`
	// Targets are the numbers of the game, in the order of the players' marks. They follow
	// from the settings (rules.from_ten), so they aren't part of the JSON.
	Targets []uint8       `json:"-"`
	Players []PlayerState `json:"players"`
	// Turns lists every turn in the order they were thrown; the last one may still be in progress.
	Turns []Turn `json:"turns"`
	// hits is whether each dart of the turns scored a mark, by the dart's ID (see Hit).
	hits map[int64]bool
}

// Hit reports whether the dart with the ID scored a mark that counted (see Stats.Marks);
// ok is false for a dart that isn't part of a turn (bulling off).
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
	Marks    []int        `json:"marks"`    // per dart: the marks that counted, see Stats.Marks
	Points   int          `json:"points"`   // scored in this turn, by the thrower or (cut-throat) for the opponents
	Complete bool         `json:"complete"` // false while the player still throws
}

// Play replays the darts of a game and returns the resulting state.
// A player who has closed every number and has no fewer points than any opponent
// (Standard), or no more (Cut-Throat), wins the leg, see package turn.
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

// Dead reports whether the number s.Targets[k] is dead: every player still in the game has
// closed it, so more marks on it score nothing.
func (s State) Dead(k int) bool {
	for _, p := range s.Players {
		if !p.Left && p.Marks[k] < MarksToClose {
			return false
		}
	}
	return true
}

// PlayLog replays a game's log of darts and takeouts, see Play.
func PlayLog(s Settings, playerIDs []int64, log turn.Log) (State, error) {
	st := State{Variant: s.Variant, Targets: s.Targets(), Turns: []Turn{}, hits: map[int64]bool{}}
	for _, id := range playerIDs {
		st.Players = append(st.Players, PlayerState{PlayerID: id, Marks: make([]int, len(st.Targets))})
	}

	t := log.Turn(len(st.Players))
	t.OnLegStart = func() {
		for i := range st.Players {
			st.Players[i].Marks, st.Players[i].Points = make([]int, len(st.Targets)), 0
		}
	}
	t.OnLeave = func() int { return st.winner(s.Variant, t) }
	t.OnRoundLimit = func() int { return t.Leader(st.compareAtLimit(s.Variant)) }
	var cur *Turn // the turn being thrown

	err := log.Replay(t, func(i int, d throw.Dart) error {
		if err := d.Validate(); err != nil {
			return fmt.Errorf("dart %d: %w", i+1, err)
		}

		p := &st.Players[t.Player]
		if t.Dart == 0 {
			st.Turns = append(st.Turns, Turn{PlayerID: p.PlayerID, Set: t.Set, Leg: t.Leg, Round: t.Round})
			cur = &st.Turns[len(st.Turns)-1]
		}
		marks, points := st.throw(s.Variant, t, d)
		p.Stats.Darts++
		p.Stats.Marks += marks
		cur.Darts, cur.Marks = append(cur.Darts, d), append(cur.Marks, marks)
		st.hits[d.ID] = marks > 0
		cur.Points += points

		if winner := st.winner(s.Variant, t); winner >= 0 {
			t.FinishFor(winner)
			return nil
		}
		t.Advance()
		return nil
	})
	if err != nil {
		return State{}, err
	}

	// Only the turn still being thrown is open, also after a turn was cut short by a
	// skip, by its player leaving or by a takeout.
	for i := range st.Turns {
		st.Turns[i].Complete = i < len(st.Turns)-1 || !t.Throwing()
	}

	for i := range st.Players {
		p := &st.Players[i]
		p.Record = t.Records[i]
		p.Stats.MPR = MPR(p.Stats.Marks, p.Stats.Darts)
	}

	st.State = t.State(playerIDs)
	return st, nil
}

// throw counts dart d of the player who is up: it closes their number, and what is left
// of its marks scores while an opponent still has the number open. It returns the marks
// that counted and the points scored.
func (st *State) throw(v Variant, t *turn.Turn, d throw.Dart) (marks, points int) {
	k := st.targetIndex(d)
	if k < 0 {
		return 0, 0
	}
	p := &st.Players[t.Player]
	hits := d.Segment.Multiplier()
	closing := min(hits, MarksToClose-p.Marks[k])
	p.Marks[k] += closing
	marks = closing
	extra := hits - closing
	if extra == 0 {
		return marks, 0
	}

	value := int(st.Targets[k]) * extra
	open := 0 // opponents still in the game who haven't closed the number
	for i := range st.Players {
		o := &st.Players[i]
		if i == t.Player || t.Records[i].Left || o.Marks[k] >= MarksToClose {
			continue
		}
		open++
		if v == VariantCutThroat {
			o.Points += value
		}
	}
	if open == 0 {
		return marks, 0
	}
	if v == VariantCutThroat {
		return marks + extra, value * open
	}
	p.Points += value
	return marks + extra, value
}

// MPR is the marks per round of three darts, 0 without darts.
func MPR(marks, darts int) float64 {
	if darts == 0 {
		return 0
	}
	return float64(marks) * turn.DartsPerTurn / float64(darts)
}

// winner returns the index of the player who wins the leg now, -1 if nobody does. Not
// only the player who is up can: in Cut-Throat their points can put an opponent who has
// closed everything level, and when a player leaves, whoever was behind them may be
// ahead now. The player who is up comes first, so with equal points whoever has just
// closed everything wins.
func (st *State) winner(v Variant, t *turn.Turn) int {
	if st.wins(v, t, t.Player) {
		return t.Player
	}
	for i := range st.Players {
		if i != t.Player && st.wins(v, t, i) {
			return i
		}
	}
	return -1
}

// compareAtLimit compares two players at the round limit for turn.Turn.Leader: the one with
// more points is ahead (Standard), with fewer (Cut-Throat); with equal points the one with
// more marks.
func (st *State) compareAtLimit(v Variant) func(a, b int) int {
	return func(a, b int) int {
		pa, pb := st.Players[a], st.Players[b]
		points := cmp.Compare(pb.Points, pa.Points)
		if v == VariantCutThroat {
			points = -points
		}
		return cmp.Or(points, cmp.Compare(pb.totalMarks(), pa.totalMarks()))
	}
}

// wins reports whether player i wins the leg: they are still in the game, have closed
// every number, and no opponent still in the game is ahead of them, i.e. has more points
// (Standard) or fewer (Cut-Throat). Equal points are enough.
func (st *State) wins(v Variant, t *turn.Turn, i int) bool {
	p := st.Players[i]
	if t.Records[i].Left || !p.Closed() {
		return false
	}
	for k, o := range st.Players {
		if k == i || t.Records[k].Left {
			continue
		}
		if v == VariantCutThroat && o.Points < p.Points || v == VariantStandard && o.Points > p.Points {
			return false
		}
	}
	return true
}

// targetIndex returns the index in st.Targets of the number the dart hit, -1 for a miss or
// a number that isn't part of the game.
func (st *State) targetIndex(d throw.Dart) int {
	if d.Segment == dartboard.Miss {
		return -1
	}
	return slices.Index(st.Targets, d.Number)
}
