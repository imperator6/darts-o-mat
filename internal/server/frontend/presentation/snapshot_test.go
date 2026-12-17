package presentation

import (
	"encoding/json"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func snapshotGame(score uint64) game.Game {
	return game.Game{ID: 1, Settings: game.Settings{
		Mode: game.ModeX01, Legs: 1, Sets: 1,
		Rules: &x01.Settings{StartScore: score, OutMode: x01.OutModeDouble},
	}, Participants: []game.Participant{{PlayerID: 10}, {PlayerID: 20}}}
}

func snapshotDart(id int64, number uint8, segment dartboard.Segment) throw.Dart {
	return throw.Dart{ID: id, Number: number, Segment: segment}
}

func deriveTest(t *testing.T, g game.Game, entries ...throw.Dart) Snapshot {
	t.Helper()
	state, err := g.Play(entries)
	if err != nil {
		t.Fatal(err)
	}
	// Observing cannot change scores, order, stats or outcomes.
	observed, err := g.PlayObserved(entries, func(_ turn.Step) {})
	if err != nil || !reflect.DeepEqual(state, observed) {
		t.Fatalf("observed replay differs: %v", err)
	}
	snapshot, err := Derive(service.GameView{Game: g, State: state, Darts: entries, Started: true})
	if err != nil {
		t.Fatal(err)
	}
	return snapshot
}

func TestSnapshotFingerprints(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	entries := []throw.Dart{snapshotDart(1, 20, dartboard.Triple), snapshotDart(2, 20, dartboard.Single)}
	base := deriveTest(t, g, entries...)
	repeat := deriveTest(t, g, entries...)
	if !reflect.DeepEqual(base, repeat) {
		t.Fatal("identical views differ")
	}
	copyEntries := append([]throw.Dart(nil), entries...)
	coordinate := 12.0
	copyEntries[0].X, copyEntries[0].Y = &coordinate, &coordinate
	copyEntries[0].CreatedAt = time.Now()
	same := deriveTest(t, g, copyEntries...)
	if !reflect.DeepEqual(base, same) {
		t.Fatal("ordinary coordinates or timestamps affect cues")
	}
	copyEntries[0].Segment = dartboard.Double
	corrected := deriveTest(t, g, copyEntries...)
	if corrected.Entries[0].Key == base.Entries[0].Key ||
		corrected.Entries[1].Prefix == base.Entries[1].Prefix {
		t.Fatal("same-ID correction did not invalidate its suffix")
	}
	short := deriveTest(t, g, entries[:1]...)
	if short.Entries[0].Prefix != base.Entries[0].Prefix {
		t.Fatal("append changes retained prefix")
	}
}

func TestSnapshotVisitsAndWins(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		score      uint64
		legs, sets int
		darts      []throw.Dart
		want       []string
	}{
		{"180", 501, 1, 1, []throw.Dart{snapshotDart(1, 20, dartboard.Triple), snapshotDart(2, 20, dartboard.Triple), snapshotDart(3, 20, dartboard.Triple)}, []string{"dart-thrown", "visit-completed", "turn-started"}},
		{"bust", 40, 1, 1, []throw.Dart{snapshotDart(1, 20, dartboard.Triple)}, []string{"dart-thrown", "bust", "turn-started"}},
		{"bullseye match", 50, 1, 1, []throw.Dart{snapshotDart(1, 25, dartboard.Bullseye)}, []string{"dart-thrown", "visit-completed", "match-won"}},
		{"leg", 40, 2, 1, []throw.Dart{snapshotDart(1, 20, dartboard.Double)}, []string{"dart-thrown", "visit-completed", "leg-won", "turn-started"}},
		{"set", 40, 1, 2, []throw.Dart{snapshotDart(1, 20, dartboard.Double)}, []string{"dart-thrown", "visit-completed", "set-won", "turn-started"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := snapshotGame(tt.score)
			g.Legs, g.Sets = tt.legs, tt.sets
			s := deriveTest(t, g, tt.darts...)
			var kinds []string
			for _, fact := range s.Entries[len(s.Entries)-1].Facts {
				kinds = append(kinds, fact.Kind)
			}
			if !reflect.DeepEqual(kinds, tt.want) {
				t.Fatalf("%v, want %v", kinds, tt.want)
			}
			if tt.name == "180" && s.Entries[2].Facts[1].Effect != "visit.180" {
				t.Fatal("180 not distinguished")
			}
		})
	}
}

func TestSnapshotTakeoutAndCheckout(t *testing.T) {
	t.Parallel()
	g := snapshotGame(40)
	board := int64(1)
	g.Participants[0].BoardID = &board
	darts := []throw.Dart{snapshotDart(1, 0, dartboard.Miss), snapshotDart(2, 0, dartboard.Miss), snapshotDart(3, 0, dartboard.Miss)}
	waiting := deriveTest(t, g, darts...)
	if waiting.CheckoutReady {
		t.Fatal("checkout early while waiting for takeout")
	}
	darts = append(darts, throw.Dart{ID: 4, Takeout: true})
	ready := deriveTest(t, g, darts...)
	facts := ready.Entries[3].Facts
	if !ready.CheckoutReady || len(facts) != 2 || facts[1].Caller != "checkout.40" || facts[1].Anchor != ready.Anchor {
		t.Fatalf("missing actionable checkout: %+v", facts)
	}
	for _, mode := range []x01.OutMode{x01.OutModeSingle, x01.OutModeDouble, x01.OutModeMaster} {
		g := snapshotGame(169)
		g.Rules.(*x01.Settings).OutMode = mode
		s := deriveTest(t, g)
		eligible := len(mode.Checkout(169, 3)) > 0
		if got := s.Lifecycle[0].Caller != ""; got != eligible {
			t.Fatalf("checkout differs from domain for %v", mode)
		}
	}
}

func TestSnapshotRoundLimitAndSkip(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	g.RoundLimit = 1
	entries := []throw.Dart{snapshotDart(1, 20, dartboard.Single), {ID: 2, Skip: true, PlayerID: 10}, {ID: 3, Skip: true, PlayerID: 20}}
	s := deriveTest(t, g, entries...)
	if facts := s.Entries[1].Facts; len(facts) < 1 || facts[0].Kind != "visit-completed" || facts[0].Score != 20 {
		t.Fatalf("cut-short visit: %+v", facts)
	}
	facts := s.Entries[2].Facts
	if len(facts) != 1 || facts[0].Kind != "match-won" || facts[0].Player != 10 {
		t.Fatalf("round-limit winner: %+v", facts)
	}
}

func TestSnapshotCallsInOtherModes(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	g.Mode, g.Rules = game.ModeAroundTheClock, &aroundtheclock.Settings{}
	s := deriveTest(t, g, snapshotDart(1, 1, dartboard.Single), snapshotDart(2, 20, dartboard.Triple))
	if f := s.Entries[0].Facts[0]; f.Caller != "dart.s1" || f.Category != "darts" {
		t.Fatalf("target hit: %+v", f)
	}
	if f := s.Entries[1].Facts[0]; f.Caller != "" {
		t.Fatalf("target miss is spoken: %+v", f)
	}
	next := deriveTest(t, g).Lifecycle[0]
	if next.Caller != "dart.s1" || next.Category != "checkout" || next.Anchor == "" {
		t.Fatalf("next target: %+v", next)
	}
}

func TestSnapshotOtherModesAndBullOff(t *testing.T) {
	t.Parallel()
	g := snapshotGame(501)
	g.Mode, g.Rules = game.ModeAroundTheClock, &aroundtheclock.Settings{}
	s := deriveTest(t, g, snapshotDart(1, 20, dartboard.Triple))
	if f := s.Entries[0].Facts[0]; f.Effect != "miss" || f.Caller != "" {
		t.Fatalf("target miss: %+v", f)
	}
	g = snapshotGame(501)
	g.BullOff = true
	entries := []throw.Dart{snapshotDart(1, 25, dartboard.Bull), snapshotDart(2, 20, dartboard.Single)}
	s = deriveTest(t, g, entries...)
	if f := s.Entries[0].Facts[0]; f.Effect != "bull" || f.Caller != "" {
		t.Fatalf("bull-off: %+v", f)
	}
	coordinate := 10.0
	entries[0].X, entries[0].Y = &coordinate, &coordinate
	changed := deriveTest(t, g, entries...)
	if changed.Entries[0].Key == s.Entries[0].Key {
		t.Fatal("bull-off coordinates did not change fingerprint")
	}
}

func TestSnapshotPayloadIsLinear(t *testing.T) {
	t.Parallel()
	small, large := longView(t, 250), longView(t, 1000)
	sizes := make([]int, 2)
	for i, v := range []service.GameView{small, large} {
		s, err := Derive(v)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		sizes[i] = len(data)
	}
	// Four times the darts may cost a little more than four times the bytes for
	// the larger numbers, but nothing close to the sixteen of a quadratic payload.
	if ratio := float64(sizes[1]) / float64(sizes[0]); ratio > 4.5 {
		t.Fatalf("payload grows by %.1f for four times the log: %v", ratio, sizes)
	}
}

// longView is an X01 game of four players with n darts of mixed visits: derivation time
// and payload size are measured on it.
func longView(tb testing.TB, n int) service.GameView {
	tb.Helper()
	g := snapshotGame(100000)
	g.Participants = append(g.Participants, game.Participant{PlayerID: 30}, game.Participant{PlayerID: 40})
	pattern := []struct {
		number  uint8
		segment dartboard.Segment
	}{{20, dartboard.Triple}, {5, dartboard.Single}, {0, dartboard.Miss}, {19, dartboard.Double}, {20, dartboard.Single}, {25, dartboard.Bull}, {1, dartboard.Triple}}
	entries := make([]throw.Dart, n)
	for i := range entries {
		p := pattern[i*i%len(pattern)]
		entries[i] = snapshotDart(int64(i+1), p.number, p.segment)
	}
	state, err := g.Play(entries)
	if err != nil {
		tb.Fatal(err)
	}
	return service.GameView{Game: g, State: state, Darts: entries, Started: true}
}

// BenchmarkDerive compares a quarter-size and a full-size log: time per dart and
// bytes per dart stay the same when the derivation is linear.
func BenchmarkDerive(b *testing.B) {
	for _, n := range []int{250, 1000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			v := longView(b, n)
			var payload int
			b.ReportAllocs()
			for b.Loop() {
				s, err := Derive(v)
				if err != nil {
					b.Fatal(err)
				}
				data, err := json.Marshal(s)
				if err != nil {
					b.Fatal(err)
				}
				payload = len(data)
			}
			b.ReportMetric(float64(payload), "json-bytes")
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/dart")
		})
	}
}
