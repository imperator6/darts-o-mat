package presentation

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func kindsAt(s Snapshot, entry int) string {
	kinds := make([]string, 0, len(s.Entries[entry].Facts))
	for _, fact := range s.Entries[entry].Facts {
		kinds = append(kinds, fact.Kind)
	}
	return strings.Join(kinds, " ")
}

func factOf(t *testing.T, s Snapshot, entry int, kind string) Fact {
	t.Helper()
	for _, fact := range s.Entries[entry].Facts {
		if fact.Kind == kind {
			return fact
		}
	}
	t.Fatalf("entry %d has no %s: %s", entry, kind, kindsAt(s, entry))
	return Fact{}
}

func miss(id int64) throw.Dart { return snapshotDart(id, 0, dartboard.Miss) }

func visit(first int64, segments ...dartboard.Segment) []throw.Dart {
	darts := make([]throw.Dart, len(segments))
	for i, segment := range segments {
		darts[i] = snapshotDart(first+int64(i), 20, segment)
	}
	return darts
}

func TestSnapshotVisitTotals(t *testing.T) {
	t.Parallel()
	const (
		single = dartboard.Single
		triple = dartboard.Triple
	)
	tests := []struct {
		name      string
		darts     []throw.Dart
		total     uint64
		effect    string
		remaining uint64
	}{
		{"nothing", []throw.Dart{miss(1), miss(2), miss(3)}, 0, "", 501},
		{"100", visit(1, triple, single, single), 100, "visit.high", 401},
		{"140", visit(1, triple, triple, single), 140, "visit.high", 361},
		{"180", visit(1, triple, triple, triple), 180, "visit.180", 321},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := deriveTest(t, snapshotGame(501), tt.darts...)
			fact := factOf(t, s, 2, "visit-completed")
			if fact.Score != tt.total || fact.Effect != tt.effect || fact.Remaining != tt.remaining ||
				fact.Caller != "total."+strconv.FormatUint(tt.total, 10) {
				t.Fatalf("%+v", fact)
			}
		})
	}
}

func deriveStarted(t *testing.T, g game.Game, started bool) Snapshot {
	t.Helper()
	v := service.GameView{Game: g, Started: started}
	if started {
		state, err := g.Play(nil)
		if err != nil {
			t.Fatal(err)
		}
		v.State = state
	}
	s, err := Derive(v)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSnapshotFinishes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		darts []throw.Dart
	}{
		{"one dart", visit(1, dartboard.Double)},
		{"two darts", visit(1, dartboard.Single, dartboard.Double)},
		{"three darts", append([]throw.Dart{miss(1)}, visit(2, dartboard.Single, dartboard.Double)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			score := uint64(40)
			if len(tt.darts) > 1 {
				score = 60
			}
			s := deriveTest(t, snapshotGame(score), tt.darts...)
			last := len(tt.darts) - 1
			if got := kindsAt(s, last); !strings.HasSuffix(got, "visit-completed match-won") {
				t.Fatalf("%s", got)
			}
			if f := factOf(t, s, last, "visit-completed"); f.Remaining != 0 || f.Score != score {
				t.Fatalf("%+v", f)
			}
			for i := range last {
				if strings.Contains(kindsAt(s, i), "visit-completed") {
					t.Fatalf("visit closed early at %d", i)
				}
			}
		})
	}
}

func TestSnapshotSetsAndMatch(t *testing.T) {
	t.Parallel()
	g := snapshotGame(40)
	g.Legs, g.Sets = 2, 2
	d := func(id int64) throw.Dart { return snapshotDart(id, 20, dartboard.Double) }
	s := deriveTest(t, g, d(1), miss(2), miss(3), miss(4), d(5), miss(6), miss(7), miss(8), d(9), d(10))
	want := map[int]string{
		0: "dart-thrown visit-completed leg-won turn-started",
		4: "dart-thrown visit-completed set-won turn-started",
		8: "dart-thrown visit-completed leg-won turn-started",
		9: "dart-thrown visit-completed match-won",
	}
	for i, kinds := range want {
		if got := kindsAt(s, i); got != kinds {
			t.Errorf("entry %d: %s, want %s", i, got, kinds)
		}
	}
	// The leg after a won leg is started by the same player who just won it
	// only when the rules say so: the fact names the player who is up.
	if f := factOf(t, s, 8, "turn-started"); f.Player != 10 {
		t.Errorf("starter of the next leg: %d", f.Player)
	}
}

func TestSnapshotForfeits(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	g.Participants = append(g.Participants, game.Participant{PlayerID: 30})
	leave := throw.Dart{ID: 2, Leave: true, PlayerID: 10}
	s := deriveTest(t, g, snapshotDart(1, 20, dartboard.Single), leave, miss(3))
	if got := kindsAt(s, 1); got != "visit-completed turn-started" {
		t.Fatalf("leaving mid-visit: %s", got)
	}
	if f := factOf(t, s, 1, "visit-completed"); f.Player != 10 || f.Score != 20 || f.Remaining != 481 {
		t.Fatalf("%+v", f)
	}
	if f := factOf(t, s, 1, "turn-started"); f.Player != 20 {
		t.Fatalf("next player: %+v", f)
	}
	// A skipped turn closes the visit; it is never a dart or a bust.
	skip := throw.Dart{ID: 2, Skip: true, PlayerID: 10}
	s = deriveTest(t, g, snapshotDart(1, 20, dartboard.Single), skip)
	if got := kindsAt(s, 1); got != "visit-completed turn-started" {
		t.Fatalf("skip: %s", got)
	}
	// Leaving while not up changes nothing audible.
	s = deriveTest(t, g, throw.Dart{ID: 1, Leave: true, PlayerID: 30}, snapshotDart(2, 20, dartboard.Single))
	if got := kindsAt(s, 0); got != "" {
		t.Fatalf("leaving: %s", got)
	}
}

func TestSnapshotRoundLimitOutcome(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	g.RoundLimit = 1
	s := deriveTest(t, g, snapshotDart(1, 20, dartboard.Single), snapshotDart(2, 5, dartboard.Single), miss(3), miss(4), miss(5), miss(6))
	if got := kindsAt(s, 5); !strings.HasSuffix(got, "match-won") {
		t.Fatalf("round limit: %s", got)
	}
	if f := factOf(t, s, 5, "match-won"); f.Player != 10 {
		t.Fatalf("the leader wins: %+v", f)
	}
}

func TestSnapshotActionableCheckout(t *testing.T) {
	t.Parallel()
	// 170 is the highest double-out checkout, 169 has none.
	for score, want := range map[uint64]string{170: "checkout.170", 169: "", 40: "checkout.40"} {
		s := deriveTest(t, snapshotGame(score))
		if len(s.Lifecycle) != 1 || s.Lifecycle[0].Kind != "turn-started" || s.Lifecycle[0].Caller != want {
			t.Fatalf("%d: %+v", score, s.Lifecycle)
		}
	}
	// Manual advance: the next player's requirement is announced on the entry that
	// hands over, for that player only.
	s := deriveTest(t, snapshotGame(170), miss(1), miss(2), miss(3))
	if f := factOf(t, s, 2, "turn-started"); f.Player != 20 || f.Caller != "checkout.170" || f.Anchor != s.Anchor {
		t.Fatalf("%+v anchor %s", f, s.Anchor)
	}
	// Single and master out finish 120 in two darts; double out can't.
	for mode, want := range map[x01.OutMode]string{x01.OutModeSingle: "checkout.120", x01.OutModeMaster: "checkout.120", x01.OutModeDouble: "checkout.120"} {
		g := snapshotGame(120)
		g.Rules.(*x01.Settings).OutMode = mode
		eligible := len(mode.Checkout(120, 3)) > 0
		if s := deriveTest(t, g); (s.Lifecycle[0].Caller == want) != eligible {
			t.Fatalf("%v: %+v", mode, s.Lifecycle[0])
		}
	}
	// A game that has no darts but is not started is silent for the lifecycle.
	g := snapshotGame(40)
	v := deriveStarted(t, g, false)
	if len(v.Lifecycle) != 0 || v.Started {
		t.Fatalf("lobby: %+v", v)
	}
}

func TestSnapshotTakeoutDoesNotAnnounceEarly(t *testing.T) {
	t.Parallel()
	g := snapshotGame(40)
	board := int64(1)
	g.Participants[0].BoardID = &board
	s := deriveTest(t, g, miss(1), miss(2), miss(3))
	if strings.Contains(kindsAt(s, 2), "turn-started") || s.CheckoutReady || len(s.Lifecycle) != 0 {
		t.Fatalf("early: %s", kindsAt(s, 2))
	}
	s = deriveTest(t, g, miss(1), miss(2), miss(3), throw.Dart{ID: 4, Takeout: true})
	if got := kindsAt(s, 3); got != "takeout turn-started" {
		t.Fatal(got)
	}
	if f := factOf(t, s, 3, "turn-started"); f.Player != 20 || f.Caller != "checkout.40" {
		t.Fatalf("%+v", f)
	}
}

func TestSnapshotOtherModesHaveNoX01Rules(t *testing.T) {
	t.Parallel()
	modes := map[string]game.Settings{
		"cricket":          {Mode: game.ModeCricket, Legs: 1, Sets: 1, Rules: &cricket.Settings{Variant: cricket.VariantStandard}},
		"free throw":       {Mode: game.ModeFreeThrow, Legs: 1, Sets: 1, Rules: &freethrow.Settings{}},
		"around the clock": {Mode: game.ModeAroundTheClock, Legs: 1, Sets: 1, Rules: &aroundtheclock.Settings{}},
	}
	for name, settings := range modes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g := snapshotGame(501)
			g.Settings = settings
			s := deriveTest(t, g, visit(1, dartboard.Triple, dartboard.Single, dartboard.Triple)...)
			for _, entry := range s.Entries {
				for _, f := range entry.Facts {
					if f.Kind == "bust" || f.Remaining != 0 || strings.HasPrefix(f.Caller, "checkout.") || (f.Kind == "visit-completed" && name != "cricket") {
						t.Fatalf("X01 fact outside X01: %+v", f)
					}
				}
			}
			// Only the games with targets announce what comes next.
			if s := deriveTest(t, g); len(s.Lifecycle) != 1 || (s.Lifecycle[0].Caller != "") != (name == "around the clock") {
				t.Fatalf("lifecycle: %+v", s.Lifecycle)
			}
		})
	}
	// A dart that misses the target of Around the Clock is a miss even if it scores.
	g := snapshotGame(501)
	g.Mode, g.Rules = game.ModeAroundTheClock, &aroundtheclock.Settings{}
	s := deriveTest(t, g, snapshotDart(1, 1, dartboard.Single), snapshotDart(2, 5, dartboard.Single))
	if factOf(t, s, 0, "dart-thrown").Effect != "hit" || factOf(t, s, 1, "dart-thrown").Effect != "miss" {
		t.Fatal("target classification")
	}
}

func TestSnapshotBullOffHasNoX01Facts(t *testing.T) {
	t.Parallel()
	g := snapshotGame(40)
	g.BullOff = true
	if s := deriveTest(t, g, snapshotDart(1, 25, dartboard.Bull)); len(s.Lifecycle) != 0 || s.CheckoutReady {
		t.Fatalf("lifecycle during bull-off: %+v", s.Lifecycle)
	}
	s := deriveTest(t, g, snapshotDart(1, 25, dartboard.Bull), snapshotDart(2, 25, dartboard.Bullseye))
	for i := range s.Entries {
		for _, f := range s.Entries[i].Facts {
			if f.Kind == "visit-completed" || (f.Kind == "dart-thrown" && f.Caller != "") {
				t.Fatalf("bull-off fact: %+v", f)
			}
		}
	}
	if f := factOf(t, s, 1, "turn-started"); f.Player != 20 || f.Caller != "checkout.40" {
		t.Fatalf("first leg turn after bull-off: %+v", f)
	}
}

// Appending darts keeps every earlier entry and fact as it was and adds the new
// facts in log order, so one merged update announces all of them.
func TestSnapshotAppendKeepsPrefix(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	all := visit(1, dartboard.Triple, dartboard.Triple, dartboard.Triple)
	before := deriveTest(t, g, all[:1]...)
	after := deriveTest(t, g, all...)
	if !reflect.DeepEqual(before.Entries, after.Entries[:1]) {
		t.Fatal("append changed the retained entry")
	}
	var kinds []string
	for i := len(before.Entries); i < len(after.Entries); i++ {
		kinds = append(kinds, kindsAt(after, i))
	}
	if !reflect.DeepEqual(kinds, []string{"dart-thrown", "dart-thrown visit-completed turn-started"}) {
		t.Fatalf("%q", kinds)
	}
}

func TestSnapshotLiveStart(t *testing.T) {
	t.Parallel()
	g := snapshotGame(170)
	lobby := deriveStarted(t, g, false)
	started := deriveStarted(t, g, true)
	if lobby.Started || len(lobby.Lifecycle) != 0 {
		t.Fatalf("%+v", lobby)
	}
	if !started.Started || len(started.Lifecycle) != 1 || started.Lifecycle[0].Caller != "checkout.170" ||
		started.Lifecycle[0].Player != 10 || started.Epoch != lobby.Epoch {
		t.Fatalf("%+v", started)
	}
}
