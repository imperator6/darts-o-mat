package segmenttraining

import (
	"slices"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestSettingsValidate(t *testing.T) {
	t.Parallel()
	ok := Settings{Inner: true, Hits: DefaultHits}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]Settings{
		"no segment":            {Hits: DefaultHits},
		"range reversed":        {Any: true, Hits: 10, First: 20, Last: 10},
		"range too high":        {Any: true, Hits: 10, Last: 21},
		"bad order":             {Any: true, Hits: 10, Order: "wrong"},
		"negative change":       {Any: true, Hits: 10, AfterHits: -1},
		"round skips":           {Any: true, Hits: 10, MultiplierSkips: true},
		"skip required targets": {Any: true, AllTargets: true, MultiplierSkips: true, AfterHits: 1},
		"shared sequence":       {Any: true, FinishSequence: true, Order: Ascending, AfterHits: 1},
		"descending sequence":   {Any: true, FinishSequence: true, Order: Descending, Personal: true, AfterHits: 1},
		"sequence each round":   {Any: true, FinishSequence: true, Order: Ascending, Personal: true},
		"two sequence goals":    {Any: true, FinishSequence: true, AllTargets: true, Order: Ascending, Personal: true, AfterHits: 1},
		"no hits":               {Outer: true},
		"too many":              {Double: true, Hits: 101},
	} {
		if err := s.Validate(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	for name, s := range map[string]Settings{
		"inner":       {Inner: true, Hits: 1},
		"outer":       {Outer: true, Hits: 5},
		"double":      {Double: true, Hits: 10},
		"triple":      {Triple: true, Hits: 15},
		"all at once": {Inner: true, Outer: true, Double: true, Triple: true, Hits: 100},
	} {
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSegments(t *testing.T) {
	t.Parallel()
	s := Settings{Inner: true, Double: true, Triple: true}
	want := []dartboard.Segment{dartboard.Inner, dartboard.Double, dartboard.Triple}
	if got := s.Segments(); !slices.Equal(got, want) {
		t.Errorf("segments = %v, want %v", got, want)
	}
}

// The target draw uses only enabled segment types and numbers 1 to 20 (never the bull),
// covers everything enabled across turns, and is deterministic for a game and turn.
func TestTargetDraw(t *testing.T) {
	t.Parallel()
	settings := Settings{Inner: true, Outer: true, Double: true, Triple: true, Hits: 20}
	fields := settings.fields()
	seenNumbers := map[uint8]bool{}
	seenSegments := map[dartboard.Segment]bool{}
	for gameID := int64(1); gameID <= 200; gameID++ {
		selectField := settings.selector(gameID, fields)
		for round := 1; round <= 5; round++ {
			current := &turn.Turn{Set: 1, Leg: 1, Round: round}
			target := selectField(targets.Position{}, current)
			if target.Number < 1 || target.Number > 20 {
				t.Fatalf("target number %d out of range", target.Number)
			}
			if target.Segment != dartboard.Inner && target.Segment != dartboard.Outer &&
				target.Segment != dartboard.Double && target.Segment != dartboard.Triple {
				t.Fatalf("target segment %v is not selectable", target.Segment)
			}
			if again := settings.selector(gameID, fields)(targets.Position{}, current); again != target {
				t.Errorf("same round drew %v, then %v", target, again)
			}
			seenNumbers[target.Number] = true
			seenSegments[target.Segment] = true
		}
	}
	if len(seenNumbers) != 20 {
		t.Errorf("drew %d numbers, want all 20", len(seenNumbers))
	}
	if len(seenSegments) != 4 {
		t.Errorf("drew %d segment types, want 4", len(seenSegments))
	}

	// Game 7 must keep drawing the same targets after changes to the selector.
	selectField := settings.selector(7, fields)
	for i, want := range []Target{
		{Number: 4, Segment: dartboard.Inner},
		{Number: 17, Segment: dartboard.Inner},
		{Number: 6, Segment: dartboard.Triple},
		{Number: 15, Segment: dartboard.Double},
		{Number: 4, Segment: dartboard.Outer},
	} {
		if got := selectField(targets.Position{}, &turn.Turn{Set: 1, Leg: 1, Round: i + 1}); got != want {
			t.Errorf("round %d: drew %v, want %v", i+1, got, want)
		}
	}

	// Only the enabled segment types are drawn.
	for gameID := int64(1); gameID <= 50; gameID++ {
		only := Settings{Triple: true, Hits: 20}
		target := only.selector(gameID, only.fields())(targets.Position{}, &turn.Turn{Set: 1, Leg: 1, Round: 1})
		if target.Segment != dartboard.Triple {
			t.Fatalf("game %d drew segment %v, want triple", gameID, target.Segment)
		}
	}
}

// Only an exact match of number and segment counts; a plain single (side unknown) does
// not, and neither does a dart in another segment of the same number.
func TestTargetHitExact(t *testing.T) {
	t.Parallel()
	for _, segment := range []dartboard.Segment{dartboard.Inner, dartboard.Outer, dartboard.Double, dartboard.Triple} {
		target := Target{Number: 20, Segment: segment}
		if !target.Hit(throw.Dart{Number: 20, Segment: segment}) {
			t.Errorf("%v: exact hit doesn't count", segment)
		}
		for _, other := range []dartboard.Segment{dartboard.Single, dartboard.Miss, dartboard.NoSegment, dartboard.Inner, dartboard.Outer, dartboard.Double, dartboard.Triple} {
			if other != segment && target.Hit(throw.Dart{Number: 20, Segment: other}) {
				t.Errorf("%v: dart on %v counts", segment, other)
			}
		}
		if target.Hit(throw.Dart{Number: 1, Segment: segment}) {
			t.Errorf("%v: dart on another number counts", segment)
		}
	}
	if (Target{Number: 20, Segment: dartboard.Inner}).Hit(throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bull}) {
		t.Error("bull counts as an inner 20")
	}
}

func replay(t *testing.T, s Settings, log turn.Log) State {
	t.Helper()
	st, err := PlayLog(s, log.PlayerIDs, log)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// currentTargetOf returns the target of the player who is up in the state.
func currentTargetOf(t *testing.T, st State) (int64, Target) {
	t.Helper()
	if st.CurrentPlayerID == nil {
		t.Fatal("no current player")
	}
	p, ok := st.Player(*st.CurrentPlayerID)
	if !ok {
		t.Fatalf("current player %d not found", *st.CurrentPlayerID)
	}
	if p.Target.Number == 0 {
		t.Fatal("current player has no target")
	}
	return p.PlayerID, p.Target
}

// A hit counts and keeps the turn going; a plain single with the same number and a dart
// in another segment don't count. Reaching the hits wins the leg, and the stats add up.
func TestPlayHitsAndLeg(t *testing.T) {
	t.Parallel()
	settings := Settings{Inner: true, Hits: 2}
	players := []int64{1, 2}
	log := turn.Log{PlayerIDs: players, Legs: 1, Sets: 1, GameID: 7}
	st := replay(t, settings, log)
	_, target := currentTargetOf(t, st)
	if target.Segment != dartboard.Inner {
		t.Fatalf("target segment %v, want inner", target.Segment)
	}

	miss := throw.Dart{ID: 1, PlayerID: 1, Number: target.Number, Segment: dartboard.Single}
	miss2 := throw.Dart{ID: 2, PlayerID: 1, Number: target.Number, Segment: dartboard.Outer}
	hit := throw.Dart{ID: 3, PlayerID: 1, Number: target.Number, Segment: dartboard.Inner}
	log.Entries = []throw.Dart{miss, miss2, hit}
	st = replay(t, settings, log)
	if len(st.Turns) != 1 {
		t.Fatalf("turns = %d, want 1", len(st.Turns))
	}
	tr := st.Turns[0]
	if tr.Target != target {
		t.Errorf("turn target = %v, want %v", tr.Target, target)
	}
	if want := []bool{false, false, true}; !slices.Equal(tr.Hits, want) {
		t.Errorf("turn hits = %v, want %v", tr.Hits, want)
	}
	if !tr.Complete {
		t.Error("finished turn isn't complete")
	}
	if counted, ok := st.Hit(miss.ID); !ok || counted {
		t.Errorf("hit(%d) = %v, %v, want false, true", miss.ID, counted, ok)
	}
	if counted, ok := st.Hit(hit.ID); !ok || !counted {
		t.Errorf("hit(%d) = %v, %v, want true, true", hit.ID, counted, ok)
	}
	p1, _ := st.Player(1)
	if p1.Hits != 1 || p1.Stats.Darts != 3 || p1.Stats.Hits != 1 || p1.Stats.HitRate != 1.0/3 {
		t.Errorf("player 1 after first turn: %+v", p1)
	}

	// Player 2 throws three misses.
	for range 3 {
		log.Entries = append(log.Entries, throw.Dart{ID: int64(len(log.Entries) + 1), PlayerID: 2, Segment: dartboard.Miss})
	}
	st = replay(t, settings, log)
	// Player 1 hits the target of the next turn with the first dart and wins the leg.
	_, target = currentTargetOf(t, st)
	log.Entries = append(log.Entries, throw.Dart{ID: int64(len(log.Entries) + 1), PlayerID: 1, Number: target.Number, Segment: target.Segment})
	st = replay(t, settings, log)
	if !st.GameOver || st.WinnerID == nil || *st.WinnerID != 1 {
		t.Fatalf("game over %v, winner %v, want player 1", st.GameOver, st.WinnerID)
	}
	p1, _ = st.Player(1)
	if p1.Hits != 2 || p1.Record.Legs != 1 || p1.Stats.Darts != 4 || p1.Stats.Hits != 2 {
		t.Errorf("player 1 after winning: %+v", p1)
	}
	if p1.Stats.HitRate != 0.5 {
		t.Errorf("hit rate = %v, want 0.5", p1.Stats.HitRate)
	}
}

// The target hits count per leg: they reset when a new leg starts, while the game's
// statistics keep adding up. Each leg goes on after the next starter.
func TestLegsResetHitsAndRotateStarter(t *testing.T) {
	t.Parallel()
	settings := Settings{Triple: true, Hits: 1}
	players := []int64{1, 2}
	log := turn.Log{PlayerIDs: players, Legs: 2, Sets: 1, GameID: 11}
	for len(log.Entries) < 3 {
		st := replay(t, settings, log)
		if st.GameOver {
			break
		}
		id, target := currentTargetOf(t, st)
		log.Entries = append(log.Entries, throw.Dart{ID: int64(len(log.Entries) + 1), PlayerID: id, Number: target.Number, Segment: target.Segment})
	}
	st := replay(t, settings, log)
	if len(log.Entries) != 3 {
		t.Fatalf("darts = %d, want 3", len(log.Entries))
	}
	if !st.GameOver || st.WinnerID == nil || *st.WinnerID != 1 {
		t.Fatalf("game over %v, winner %v, want player 1", st.GameOver, st.WinnerID)
	}
	p1, _ := st.Player(1)
	p2, _ := st.Player(2)
	if p1.Record.Legs != 2 || p2.Record.Legs != 1 {
		t.Errorf("legs = %d and %d, want 2 and 1", p1.Record.Legs, p2.Record.Legs)
	}
	if p1.Stats.Darts != 2 || p1.Stats.Hits != 2 || p2.Stats.Darts != 1 || p2.Stats.Hits != 1 {
		t.Errorf("stats: player 1 %+v, player 2 %+v", p1.Stats, p2.Stats)
	}
	if p1.Hits != 1 || p2.Hits != 0 {
		t.Errorf("current leg hits = %d and %d, want 1 and 0", p1.Hits, p2.Hits)
	}
	if len(st.Turns) != 3 {
		t.Errorf("turns = %d, want 3", len(st.Turns))
	}
	for i, tr := range st.Turns {
		if tr.Leg != i+1 {
			t.Errorf("turn %d is in leg %d, want %d", i, tr.Leg, i+1)
		}
	}

	// After the first leg's winning dart the next leg starts with its hits reset, before
	// its first dart.
	firstLeg := turn.Log{PlayerIDs: players, Legs: 2, Sets: 1, GameID: 11}
	st = replay(t, settings, firstLeg)
	_, target := currentTargetOf(t, st)
	firstLeg.Entries = []throw.Dart{{ID: 1, PlayerID: 1, Number: target.Number, Segment: target.Segment}}
	st = replay(t, settings, firstLeg)
	if st.GameOver || st.Leg != 2 || st.LegWinner == nil || *st.LegWinner != 1 {
		t.Errorf("after first leg: over %v leg %d winner %v", st.GameOver, st.Leg, st.LegWinner)
	}
	p1, _ = st.Player(1)
	p2, _ = st.Player(2)
	if p1.Hits != 0 || p2.Hits != 0 {
		t.Errorf("hits in new leg = %d, %d, want 0, 0", p1.Hits, p2.Hits)
	}
	if p1.Stats.Hits != 1 || p1.Stats.Darts != 1 {
		t.Errorf("player 1 stats after leg = %+v", p1.Stats)
	}
	if id, _ := currentTargetOf(t, st); id != 2 {
		t.Errorf("next leg starts with player %d, want 2", id)
	}
}

// At the round limit the player ahead in hits in the current leg wins it, with the
// later thrower of a tie ahead.
func TestRoundLimit(t *testing.T) {
	t.Parallel()
	settings := Settings{Double: true, Hits: 5}
	players := []int64{1, 2}
	log := turn.Log{PlayerIDs: players, Legs: 1, Sets: 1, RoundLimit: 1, GameID: 3}
	st := replay(t, settings, log)
	_, target := currentTargetOf(t, st)
	// Player 1: one hit, two misses.
	log.Entries = []throw.Dart{
		{ID: 1, PlayerID: 1, Number: target.Number, Segment: dartboard.Double},
		{ID: 2, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 3, PlayerID: 1, Segment: dartboard.Miss},
	}
	st = replay(t, settings, log)
	// Player 2: three misses, so player 1 is ahead when the round ends.
	for range 3 {
		log.Entries = append(log.Entries, throw.Dart{ID: int64(len(log.Entries) + 1), PlayerID: 2, Segment: dartboard.Miss})
	}
	st = replay(t, settings, log)
	if !st.GameOver || st.WinnerID == nil || *st.WinnerID != 1 {
		t.Fatalf("round limit: over %v, winner %v, want player 1", st.GameOver, st.WinnerID)
	}
	if st.LegWinner != nil {
		// The game ended with the round limit, so no leg is left waiting.
		t.Errorf("leg winner = %d after the game ended at the round limit", *st.LegWinner)
	}
}

// A tie at the round limit goes to the player who threw later in the round.
func TestRoundLimitTie(t *testing.T) {
	t.Parallel()
	settings := Settings{Outer: true, Hits: 5}
	players := []int64{1, 2}
	log := turn.Log{PlayerIDs: players, Legs: 1, Sets: 1, RoundLimit: 1, GameID: 4}
	st := replay(t, settings, log)
	_, target1 := currentTargetOf(t, st)
	log.Entries = []throw.Dart{
		{ID: 1, PlayerID: 1, Number: target1.Number, Segment: target1.Segment},
		{ID: 2, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 3, PlayerID: 1, Segment: dartboard.Miss},
	}
	st = replay(t, settings, log)
	_, target2 := currentTargetOf(t, st)
	log.Entries = append(log.Entries,
		throw.Dart{ID: 4, PlayerID: 2, Number: target2.Number, Segment: target2.Segment},
		throw.Dart{ID: 5, PlayerID: 2, Segment: dartboard.Miss},
		throw.Dart{ID: 6, PlayerID: 2, Segment: dartboard.Miss},
	)
	st = replay(t, settings, log)
	if !st.GameOver || st.WinnerID == nil || *st.WinnerID != 2 {
		t.Fatalf("round limit tie: over %v, winner %v, want player 2", st.GameOver, st.WinnerID)
	}
}

// The state hands out whether darts of a turn hit the target and ignores darts outside
// turns (bull-off).
func TestHitOutsideTurns(t *testing.T) {
	t.Parallel()
	settings := Settings{Inner: true, Hits: 1}
	st, err := PlayLog(settings, []int64{1, 2}, turn.Log{
		PlayerIDs: []int64{1, 2}, Legs: 1, Sets: 1, BullOff: true,
		Entries: []throw.Dart{
			{ID: 1, PlayerID: 1, Number: 25, Segment: dartboard.Bull},
			{ID: 2, PlayerID: 2, Number: 25, Segment: dartboard.Bullseye},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Hit(1); ok {
		t.Error("bull-off dart reported as part of a turn")
	}
	if len(st.Turns) != 0 {
		t.Errorf("turns = %d during bull-off, want 0", len(st.Turns))
	}
}

// Replaying the same log with the same game ID gives the same target for every turn,
// with a different game ID the draw may differ.
func TestDeterministicReplay(t *testing.T) {
	t.Parallel()
	settings := Settings{Inner: true, Outer: true, Double: true, Triple: true, Hits: 5}
	players := []int64{1, 2}
	darts := []throw.Dart{
		{ID: 1, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 2, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 3, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 4, PlayerID: 2, Segment: dartboard.Miss},
	}
	first := replay(t, settings, turn.Log{Entries: darts, PlayerIDs: players, Legs: 1, Sets: 1, GameID: 99})
	second := replay(t, settings, turn.Log{Entries: darts, PlayerIDs: players, Legs: 1, Sets: 1, GameID: 99})
	if len(first.Turns) != len(second.Turns) || len(first.Turns) == 0 {
		t.Fatalf("turn counts differ or none: %d, %d", len(first.Turns), len(second.Turns))
	}
	for i := range first.Turns {
		if first.Turns[i].Target != second.Turns[i].Target {
			t.Errorf("turn %d target %v then %v", i, first.Turns[i].Target, second.Turns[i].Target)
		}
	}
}

func TestSharedRoundTarget(t *testing.T) {
	t.Parallel()
	settings := Settings{Inner: true, Outer: true, Double: true, Triple: true, Hits: 20}
	log := turn.Log{GameID: 42, PlayerIDs: []int64{7, 13, 19}}
	fields := []Target{{Number: 11, Segment: dartboard.Outer}, {Number: 2, Segment: dartboard.Triple}}
	for i, want := range fields {
		round := i + 1
		for _, id := range log.PlayerIDs {
			st := replay(t, settings, log)
			if current, target := currentTargetOf(t, st); current != id || target != want || st.Round != round {
				t.Fatalf("round %d: player %d aims at %v, want player %d aiming at %v", st.Round, current, target, id, want)
			}
			for _, p := range st.Players {
				if p.Target != want {
					t.Errorf("round %d: player %d shows %v, want %v", round, p.PlayerID, p.Target, want)
				}
			}
			for range 3 {
				log.Entries = append(log.Entries, throw.Dart{ID: int64(len(log.Entries) + 1), PlayerID: id, Number: want.Number, Segment: want.Segment})
			}
		}
	}
	st := replay(t, settings, log)
	for _, p := range st.Players {
		if p.Hits != 6 {
			t.Errorf("player %d scored %d hits, want 6", p.PlayerID, p.Hits)
		}
	}
	for _, visit := range st.Turns {
		if visit.Target != fields[visit.Round-1] {
			t.Errorf("wrong target in history: %+v", visit)
		}
	}
}

func TestCombinedTargets(t *testing.T) {
	t.Parallel()
	for _, settings := range []Settings{{Single: true, Hits: 1}, {Any: true, Hits: 1}} {
		st, err := Play(settings, []int64{1}, nil)
		if err != nil {
			t.Fatal(err)
		}
		target := st.Players[0].Target
		for _, segment := range []dartboard.Segment{dartboard.Inner, dartboard.Outer, dartboard.Single, dartboard.Double, dartboard.Triple, dartboard.Miss} {
			dart := throw.Dart{Number: target.Number, Segment: segment}
			want := segment.IsSingle() || (settings.Any && segment != dartboard.Miss)
			if target.Hit(dart) != want {
				t.Errorf("target %+v, segment %v: want hit %v", target, segment, want)
			}
			dart.Number = target.Number%20 + 1
			if target.Hit(dart) {
				t.Errorf("target %+v accepted another number", target)
			}
		}
		aim := Aim(settings, st, 1)
		if !target.Hit(aim) || aim.Validate() != nil {
			t.Errorf("invalid aim %v for %+v", aim, target)
		}
	}
}

func TestTrainingTargetChanges(t *testing.T) {
	t.Parallel()
	first := throw.Dart{Number: 10, Segment: dartboard.Single}
	miss := throw.Dart{Segment: dartboard.Miss}
	for _, tc := range []struct {
		name         string
		personal     bool
		after        int
		wantA, wantB uint8
	}{
		{"shared round", false, 0, 10, 10},
		{"personal round", true, 0, 10, 11},
		{"shared hit", false, 1, 11, 11},
		{"personal hit", true, 1, 11, 10},
	} {
		s := Settings{First: 10, Last: 12, Any: true, Hits: 3, Order: Ascending, Personal: tc.personal, AfterHits: tc.after}
		st := replay(t, s, turn.Log{PlayerIDs: []int64{1, 2}, Entries: []throw.Dart{first, miss, miss}})
		a, b := st.Players[0], st.Players[1]
		if a.Target.Number != tc.wantA || b.Target.Number != tc.wantB || a.Hits != 1 || b.Hits != 0 {
			t.Errorf("%s: got %+v and %+v", tc.name, a, b)
		}
	}
}

func TestSharedHitsAndReset(t *testing.T) {
	t.Parallel()
	s := Settings{First: 10, Last: 12, Any: true, Hits: 2, Order: Descending, AfterHits: 2}
	hit := throw.Dart{Number: 12, Segment: dartboard.Single}
	miss := throw.Dart{Segment: dartboard.Miss}
	log := turn.Log{PlayerIDs: []int64{1, 2}, Legs: 2, Entries: []throw.Dart{hit, miss, miss, hit}}
	st := replay(t, s, log)
	for _, p := range st.Players {
		if p.Target.Number != 11 || p.Hits != 1 {
			t.Fatalf("shared change after one hit each: %+v", p)
		}
	}
	log.Entries = append(log.Entries, throw.Dart{Number: 11, Segment: dartboard.Single})
	st = replay(t, s, log)
	if st.Leg != 2 || st.Players[1].Legs != 1 {
		t.Fatalf("expected second player to take the leg: %+v", st)
	}
	for _, p := range st.Players {
		if p.Hits != 0 || p.Target.Number != 12 {
			t.Errorf("leg did not reset: %+v", p)
		}
	}
}

func TestTrainingSkipsAndBull(t *testing.T) {
	t.Parallel()
	s := Settings{First: 18, Last: 20, Any: true, Bull: true, Hits: 2, Order: Ascending, AfterHits: 1, MultiplierSkips: true}
	log := turn.Log{PlayerIDs: []int64{1}, Entries: []throw.Dart{{Number: 18, Segment: dartboard.Triple}}}
	st := replay(t, s, log)
	p := st.Players[0]
	if p.Hits != 1 || p.Target.Number != dartboard.BullNumber || st.Turns[0].From.Number != 18 {
		t.Fatalf("expected one hit, next target bull: %+v", st)
	}
	d := Aim(s, st, 1)
	if d.Segment != dartboard.Bull {
		t.Fatalf("bot aimed at %v", d)
	}
	log.Entries = append(log.Entries, d)
	if !replay(t, s, log).GameOver {
		t.Error("bull did not end the game")
	}
}

func TestFinishSequence(t *testing.T) {
	t.Parallel()
	s := ClockSettings()
	s.First, s.MultiplierSkips = 19, true
	players := []int64{1, 2}
	log := turn.Log{PlayerIDs: players}
	log.Entries = []throw.Dart{{ID: 1, PlayerID: 1, Number: 19, Segment: dartboard.Triple}}
	st := replay(t, s, log)
	p := st.Players[0]
	if st.GameOver || p.Target.Number != dartboard.BullNumber || p.Hits != 2 || p.Stats.Hits != 1 || st.Players[1].Target.Number != 19 {
		t.Fatalf("triple on 19 must leave the bull for player 1 and player 2 on 19: %+v", st.Players)
	}
	log.Entries = append(log.Entries, throw.Dart{ID: 2, PlayerID: 1, Number: dartboard.BullNumber, Segment: dartboard.Bullseye})
	st = replay(t, s, log)
	p = st.Players[0]
	if st.WinnerID == nil || *st.WinnerID != 1 || p.Hits != s.Goal() || p.Target.Number != 0 || p.Stats.Hits != 2 {
		t.Fatalf("bullseye must finish the sequence in one step: %+v", st)
	}

	s.Bull = false
	log.Entries = log.Entries[:1]
	st = replay(t, s, log)
	if !st.GameOver || st.Players[0].Hits != s.Goal() || st.Players[0].Stats.Hits != 1 {
		t.Fatalf("without bull, a jump past the end must finish at the goal: %+v", st)
	}

	s.First = 1
	log.RoundLimit = 1
	log.Entries = []throw.Dart{
		{ID: 1, PlayerID: 1, Number: 1, Segment: dartboard.Triple},
		{ID: 2, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 3, PlayerID: 1, Segment: dartboard.Miss},
		{ID: 4, PlayerID: 2, Number: 1, Segment: dartboard.Single},
		{ID: 5, PlayerID: 2, Number: 2, Segment: dartboard.Single},
		{ID: 6, PlayerID: 2, Segment: dartboard.Miss},
	}
	st = replay(t, s, log)
	if st.WinnerID == nil || *st.WinnerID != 1 {
		t.Fatalf("round limit must favor three steps over two hits: %+v", st.Players)
	}
}

func TestAllTargets(t *testing.T) {
	t.Parallel()
	s := Settings{First: 19, Last: 20, Triple: true, Bull: true, AllTargets: true, AfterHits: 2}
	log := turn.Log{GameID: 42, PlayerIDs: []int64{1}}
	seen := map[Target]bool{}
	for i := 0; i < 5; i++ {
		st := replay(t, s, log)
		field := st.Players[0].Target
		if seen[field] != (i%2 == 1) {
			t.Fatalf("unexpected repeat at dart %d: %v", i+1, field)
		}
		seen[field] = true
		log.Entries = append(log.Entries, field.Aim())
	}
	st := replay(t, s, log)
	if !st.GameOver || st.Players[0].Hits != 3 || st.Players[0].Stats.Hits != 5 {
		t.Fatalf("expected three distinct targets in five hits: %+v", st)
	}
}

func TestFixedTraining(t *testing.T) {
	t.Parallel()
	for _, s := range []Settings{{Triple: true, First: 20, Last: 20, Hits: 2}, {Bull: true, Hits: 2}} {
		log := turn.Log{PlayerIDs: []int64{1}}
		st := replay(t, s, log)
		d := Aim(s, st, 1)
		log.Entries = []throw.Dart{d, d}
		if !replay(t, s, log).GameOver {
			t.Errorf("fixed target %v changed", d)
		}
	}
}
