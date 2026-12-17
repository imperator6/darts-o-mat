package game

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
)

func TestRulesMustFitTheMode(t *testing.T) {
	t.Parallel()
	ok := Settings{Mode: ModeX01, Legs: 1, Sets: 1, RoundLimit: MaxRoundLimit, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]Settings{
		"rules of another mode": {Mode: ModeX01, Legs: 1, Sets: 1, Rules: &segmenttraining.Settings{}},
		"no rules":              {Mode: ModeX01, Legs: 1, Sets: 1},
		"unknown mode":          {Mode: "darts-bowling", Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}},
		"invalid rules":         {Mode: ModeX01, Legs: 1, Sets: 1, Rules: &x01.Settings{}},
	} {
		if err := s.Validate(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// Every mode has the standard discipline first, and its rules name one of its disciplines.
func TestDisciplines(t *testing.T) {
	t.Parallel()
	for m := range modes {
		disciplines := Disciplines(m)
		if len(disciplines) == 0 || disciplines[0] != StandardDiscipline {
			t.Errorf("%s: disciplines %q, want the standard one first", m, disciplines)
		}
		if d := DisciplineOf(m, NewRules(m)); !slices.Contains(disciplines, d) {
			t.Errorf("%s: discipline %q isn't one of %q", m, d, disciplines)
		}
	}
	if d := Disciplines("darts"); d != nil {
		t.Errorf("disciplines of a mode that doesn't exist: %q", d)
	}
	if d := DisciplineOf(ModeCricket, &cricket.Settings{Variant: cricket.VariantStandard}); d != StandardDiscipline {
		t.Errorf("discipline of cricket from 15 = %q, want the standard one", d)
	}
	if d := DisciplineOf(ModeCricket, &cricket.Settings{Variant: cricket.VariantCutThroat, FromTen: true}); d != CricketFromTen {
		t.Errorf("discipline of cricket from 10 = %q, want %q", d, CricketFromTen)
	}
	clock := segmenttraining.ClockSettings()
	clock.First, clock.Last = 1, 20
	clock.Bull = false
	clock.MultiplierSkips = true
	if d := DisciplineOf(ModeSegmentTraining, &clock); d != TrainingClock {
		t.Errorf("clock without bull and with skips: got %q", d)
	}
	clock.First = 15
	if d := DisciplineOf(ModeSegmentTraining, &clock); d != TrainingSequence {
		t.Errorf("shortened clock: got %q, want sequence", d)
	}
	clock.First, clock.Double = 1, true
	if d := DisciplineOf(ModeSegmentTraining, &clock); d != TrainingSequence {
		t.Errorf("sequence with extra double targets: got %q, want sequence", d)
	}
}

// The rules are written as "rules", and read into the type of the mode once it is prepared.
func TestRulesJSON(t *testing.T) {
	t.Parallel()
	clock := segmenttraining.ClockSettings()
	out, err := json.Marshal(Settings{Mode: ModeSegmentTraining, Rules: &clock})
	if err != nil {
		t.Fatal(err)
	}
	var s Settings
	s.Rules = NewRules(ModeSegmentTraining)
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatal(err)
	}
	if r, ok := s.Rules.(*segmenttraining.Settings); !ok || *r != clock {
		t.Errorf("rules read back = %#v from %s", s.Rules, out)
	}
	if NewRules("nope") != nil {
		t.Error("rules of a mode that doesn't exist")
	}
}

// Cricket's variant is written by name, and an unknown one is refused.
func TestCricketRulesJSON(t *testing.T) {
	t.Parallel()
	ok := Settings{Mode: ModeCricket, Legs: 1, Sets: 1, RoundLimit: MaxRoundLimit, Rules: &cricket.Settings{Variant: cricket.VariantCutThroat}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(ok)
	if err != nil {
		t.Fatal(err)
	}
	s := Settings{Rules: NewRules(ModeCricket)}
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatal(err)
	}
	if r, ok := s.Rules.(*cricket.Settings); !ok || r.Variant != cricket.VariantCutThroat {
		t.Errorf("rules read back = %#v from %s", s.Rules, out)
	}
	if err := (Settings{Mode: ModeCricket, Legs: 1, Sets: 1, Rules: &cricket.Settings{}}).Validate(); err == nil {
		t.Error("cricket without a variant is valid")
	}
	if err := (Settings{Mode: ModeCricket, Legs: 1, Sets: 1, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}).Validate(); err == nil {
		t.Error("cricket with the rules of X01 is valid")
	}
}

// A mode without a winner has no legs, sets or bull-off and isn't open for strangers; a game of one
// player is fine, and so is a time per turn.
func TestNoWinnerModeSettings(t *testing.T) {
	t.Parallel()
	settings := Settings{Mode: ModeFreeThrow, Legs: 1, Sets: 1, RoundLimit: MaxRoundLimit, Rules: &freethrow.Settings{}}
	g := Game{Settings: settings, Participants: []Participant{{PlayerID: 1}}}
	if err := g.Validate(); err != nil {
		t.Fatalf("free throw alone: %v", err)
	}
	g.TurnSeconds = 30
	if err := g.Validate(); err != nil {
		t.Errorf("free throw with a time per turn: %v", err)
	}
	for name, change := range map[string]func(*Game){
		"legs":       func(g *Game) { g.Legs = 3 },
		"sets":       func(g *Game) { g.Sets = 2 },
		"bull-off":   func(g *Game) { g.BullOff = true },
		"open":       func(g *Game) { g.Lobby = Lobby{Seats: 2} },
		"board only": func(g *Game) { g.Lobby = Lobby{Seats: 2, BoardOnly: true} },
	} {
		g := Game{Settings: settings, Participants: []Participant{{PlayerID: 1}}}
		g.TurnSeconds = 30
		change(&g)
		if err := g.Validate(); !errors.Is(err, ErrNoWinner) {
			t.Errorf("free throw with %s: %v, want ErrNoWinner", name, err)
		}
	}
	legsInX01 := Settings{Mode: ModeX01, Legs: 3, Sets: 1, RoundLimit: MaxRoundLimit, Rules: &x01.Settings{StartScore: 501, OutMode: x01.OutModeDouble}}
	if err := legsInX01.Validate(); err != nil {
		t.Errorf("legs in X01: %v", err)
	}
}
