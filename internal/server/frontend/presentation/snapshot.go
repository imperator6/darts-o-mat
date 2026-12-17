package presentation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

type Fact struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Player    int64  `json:"player,omitempty"`
	Hit       string `json:"hit,omitempty"`
	Score     uint64 `json:"score,omitempty"`
	Remaining uint64 `json:"remaining,omitempty"`
	Effect    string `json:"effect,omitempty"`
	Caller    string `json:"caller,omitempty"`
	Category  string `json:"category,omitempty"`
	Anchor    string `json:"anchor,omitempty"`
}

type Entry struct {
	Key    string `json:"key"`
	Prefix string `json:"prefix"`
	Facts  []Fact `json:"facts"`
}

type Snapshot struct {
	Version       int     `json:"version"`
	Game          int64   `json:"game"`
	Mode          string  `json:"mode"`
	Epoch         string  `json:"epoch"`
	Started       bool    `json:"started"`
	Entries       []Entry `json:"entries"`
	Lifecycle     []Fact  `json:"lifecycle"`
	Anchor        string  `json:"anchor"`
	CheckoutReady bool    `json:"checkoutReady"`
}

func digest(value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Derive indexes the calculated turns once and uses one observed replay for
// lifecycle decisions. It never replays prefixes or implements scoring rules.
func Derive(v service.GameView) (Snapshot, error) {
	s := Snapshot{Version: 1, Game: v.Game.ID, Mode: string(v.Game.Mode),
		Started: v.Started, Entries: []Entry{}, Lifecycle: []Fact{}}
	var err error
	s.Epoch, err = digest(struct {
		Settings game.Settings
		Players  []int64
		Board    bool
		Closer   *int64
		Aborted  bool
	}{v.Game.Settings, v.Game.PlayerIDs(), v.Game.WaitsForTakeout(), v.Game.BullOffCloser, v.Game.Aborted()})
	if err != nil {
		return s, err
	}
	if v.State == nil {
		return s, nil
	}
	common := v.Common()
	s.Anchor = fmt.Sprintf("%d:%d:%d:%d", common.Set, common.Leg, common.Round, pointerID(common.CurrentPlayerID))
	s.CheckoutReady = v.Started && !v.Game.Aborted() && !common.GameOver &&
		!common.BullingOff && !common.WaitingForTakeout && common.DartsInTurn == 0
	bullEntries := make(map[int]bool, len(common.BullOff))
	for _, bull := range common.BullOff {
		bullEntries[bull.Entry] = true
	}
	prefix := s.Epoch
	byID := make(map[int64]int, len(v.Darts))
	for i, d := range v.Darts {
		// Coordinates affect bull-off order, but ordinary camera positions are
		// statistics, not a new presentation when the hit is unchanged.
		semantic := struct {
			ID, Player           int64
			Number               uint8
			Segment              dartboard.Segment
			Takeout, Leave, Skip bool
			X, Y                 *float64
		}{ID: d.ID, Player: d.PlayerID, Number: d.Number, Segment: d.Segment,
			Takeout: d.Takeout, Leave: d.Leave, Skip: d.Skip}
		if bullEntries[i] {
			semantic.X, semantic.Y = d.X, d.Y
		}
		key, err := digest(semantic)
		if err != nil {
			return s, err
		}
		prefix, err = digest([2]string{prefix, key})
		if err != nil {
			return s, err
		}
		s.Entries = append(s.Entries, Entry{Key: key, Prefix: prefix, Facts: []Fact{}})
		byID[d.ID] = i
	}
	add := func(index int, fact Fact) {
		entry := &s.Entries[index]
		fact.ID = fmt.Sprintf("%d:%s:%s:%d", s.Game, entry.Prefix, fact.Kind, len(entry.Facts))
		entry.Facts = append(entry.Facts, fact)
	}
	players := v.Game.PlayerIDs()
	steps := make([]turn.Step, 0, len(v.Darts))
	if _, err := v.Game.PlayObserved(v.Darts, func(step turn.Step) { steps = append(steps, step) }); err != nil {
		return s, err
	}
	for i, d := range v.Darts {
		step := steps[i]
		if d.IsDart() {
			player := d.PlayerID
			if step.Before.Player >= 0 && step.Before.Player < len(players) {
				player = players[step.Before.Player]
			}
			effect := hitEffect(v, d)
			fact := Fact{Kind: "dart-thrown", Player: player, Hit: dartCue(d), Score: d.Score(), Effect: effect}
			if !bullEntries[i] && !uncounted(v, d) {
				fact.Caller, fact.Category = fact.Hit, "darts"
			}
			add(i, fact)
		} else if d.Takeout {
			add(i, Fact{Kind: "takeout", Effect: "takeout"})
		}
	}
	if state, ok := v.State.(x01.State); ok {
		for _, visit := range state.Turns {
			if !visit.Complete || len(visit.Darts) == 0 {
				continue
			}
			i := byID[visit.Darts[len(visit.Darts)-1].ID]
			// A partial visit closed by a skip/leave/takeout belongs to that
			// closing entry, not retroactively to its last dart.
			if !visit.Bust && !visit.Checkout && len(visit.Darts) < turn.DartsPerTurn && i+1 < len(v.Darts) {
				for j := i + 1; j < len(steps); j++ {
					after := steps[j].After
					if after.Dart == 0 || after.Waiting || after.Over ||
						after.Set != visit.Set || after.Leg != visit.Leg || after.Round != visit.Round ||
						players[after.Player] != visit.PlayerID {
						i = j
						break
					}
				}
			}
			fact := Fact{Kind: "visit-completed", Player: visit.PlayerID, Score: visit.Points,
				Remaining: visit.Remaining, Category: "totals", Caller: "total." + strconv.FormatUint(visit.Points, 10)}
			switch {
			case visit.Bust:
				fact.Kind, fact.Caller, fact.Effect = "bust", "bust", "bust"
			case visit.Points == 180:
				fact.Effect = "visit.180"
			case visit.Points >= 100:
				fact.Effect = "visit.high"
			}
			add(i, fact)
		}
	}
	if state, ok := v.State.(cricket.State); ok {
		for _, visit := range state.Turns {
			// The points of a Cricket visit are announced like an X01 total.
			if !visit.Complete || len(visit.Darts) == 0 || visit.Points == 0 || visit.Points > maxTotal {
				continue
			}
			add(byID[visit.Darts[len(visit.Darts)-1].ID], Fact{Kind: "visit-completed", Player: visit.PlayerID,
				Score: uint64(visit.Points), Category: "totals", Caller: "total." + strconv.Itoa(visit.Points)})
		}
	}
	for i, step := range steps {
		if step.Outcome != "" && !v.Game.Aborted() {
			fact := Fact{Kind: step.Outcome + "-won", Player: players[step.Winner], Effect: "win." + step.Outcome}
			fact.Caller, fact.Category = fact.Effect, "wins"
			add(i, fact)
		}
		a, b := step.Before, step.After
		start := !b.Over && !b.Waiting && !b.BullOff && b.Dart == 0 &&
			(a.BullOff || a.Waiting || a.Player != b.Player || a.Round != b.Round || a.Set != b.Set || a.Leg != b.Leg || a.Dart > 0)
		if start {
			fact := Fact{Kind: "turn-started", Player: players[b.Player]}
			if i == len(steps)-1 {
				setCheckout(&fact, v, s)
			}
			add(i, fact)
		}
	}
	if v.Started && len(v.Darts) == 0 && s.CheckoutReady {
		fact := Fact{ID: fmt.Sprintf("%d:%s:start:%s", s.Game, s.Epoch, s.Anchor),
			Kind: "turn-started", Player: pointerID(common.CurrentPlayerID)}
		setCheckout(&fact, v, s)
		s.Lifecycle = append(s.Lifecycle, fact)
	}
	return s, nil
}

func pointerID(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}

// maxTotal is the highest total the caller has a recording for.
const maxTotal = 180

// targetPlayers is the state of the games in which players aim at a target
// (Around the Clock, segment training).
type targetPlayers interface {
	PlayerCount() int
	TargetPlayer(i int) (int64, targets.Target, targets.Stats)
}

// uncounted reports a dart of a game with targets or marks that didn't count (a
// dart beside the target, a Cricket dart without a mark). It stays silent, since the
// miss effect already says so.
func uncounted(v service.GameView, d throw.Dart) bool {
	state, ok := v.State.(interface{ Hit(int64) (bool, bool) })
	if !ok {
		return false
	}
	hit, counted := state.Hit(d.ID)
	return counted && !hit
}

// setCheckout adds what the current player needs next: the checkout in X01, the
// target in games with targets. Both are spoken for the turn that is up.
func setCheckout(fact *Fact, v service.GameView, snapshot Snapshot) {
	if !snapshot.CheckoutReady {
		return
	}
	playerID := pointerID(v.Common().CurrentPlayerID)
	switch state := v.State.(type) {
	case x01.State:
		player, ok := state.Player(playerID)
		if !ok {
			return
		}
		settings := v.Game.Rules.(*x01.Settings)
		if len(settings.OutMode.Checkout(player.Remaining, turn.DartsPerTurn)) == 0 {
			return
		}
		fact.Remaining, fact.Category = player.Remaining, "checkout"
		fact.Caller = "checkout." + strconv.FormatUint(player.Remaining, 10)
	case targetPlayers:
		for i := range state.PlayerCount() {
			id, target, _ := state.TargetPlayer(i)
			if id == playerID {
				fact.Category, fact.Caller = "checkout", dartCue(target.Aim())
			}
		}
	default:
		return
	}
	if fact.Caller != "" {
		fact.Anchor = snapshot.Anchor
	}
}

func dartCue(d throw.Dart) string {
	switch {
	case d.Segment == dartboard.Miss || d.Segment == dartboard.NoSegment:
		return "dart.miss"
	case d.Segment == dartboard.Bull:
		return "dart.bull"
	case d.Segment == dartboard.Bullseye:
		return "dart.bullseye"
	}
	prefix := "s"
	if d.Segment == dartboard.Double {
		prefix = "d"
	}
	if d.Segment == dartboard.Triple {
		prefix = "t"
	}
	return fmt.Sprintf("dart.%s%d", prefix, d.Number)
}

func hitEffect(v service.GameView, d throw.Dart) string {
	if state, ok := v.State.(interface{ Hit(int64) (bool, bool) }); ok {
		hit, counted := state.Hit(d.ID)
		if counted && !hit {
			return "miss"
		}
		if counted && hit && v.Game.Mode == game.ModeAroundTheClock {
			return "hit"
		}
	}
	switch {
	case d.Segment == dartboard.Miss || d.Segment == dartboard.NoSegment:
		return "miss"
	case d.Segment == dartboard.Bullseye:
		return "bullseye"
	case d.Segment == dartboard.Bull:
		return "bull"
	case d.Segment == dartboard.Double:
		return "double"
	case d.Segment == dartboard.Triple:
		return "triple"
	}
	return "dart"
}
