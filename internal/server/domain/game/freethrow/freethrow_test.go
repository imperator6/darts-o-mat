package freethrow

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func dart(playerID int64) throw.Dart {
	return throw.Dart{PlayerID: playerID, Number: 20, Segment: dartboard.Triple}
}

// darts returns n darts of the player.
func darts(playerID int64, n int) []throw.Dart {
	var out []throw.Dart
	for range n {
		out = append(out, dart(playerID))
	}
	return out
}

func current(t *testing.T, st State) int64 {
	t.Helper()
	if st.CurrentPlayerID == nil {
		t.Fatal("nobody is up, the game is over")
	}
	return *st.CurrentPlayerID
}

func TestTurnsPassAfterThreeDarts(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	entries := append(darts(1, 3), darts(2, 1)...)
	st, err := PlayLog(Settings{}, ids, turn.Log{Entries: entries, PlayerIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	if got := current(t, st); got != 2 || st.DartsInTurn != 1 {
		t.Errorf("up: player %d with %d darts, want player 2 with 1", got, st.DartsInTurn)
	}
	if len(st.Turns) != 2 || !st.Turns[0].Complete || st.Turns[1].Complete {
		t.Errorf("turns = %+v, want a complete one and one running", st.Turns)
	}
	if p, _ := st.Player(1); p.Stats.Darts != 3 {
		t.Errorf("player 1 threw %d darts, want 3", p.Stats.Darts)
	}

	// A turn cut short by a skip (time up) is over as well.
	st, _ = PlayLog(Settings{}, ids, turn.Log{Entries: append(entries, throw.Dart{PlayerID: 2, Skip: true}), PlayerIDs: ids})
	if last := st.Turns[len(st.Turns)-1]; !last.Complete || len(last.Darts) != 1 {
		t.Errorf("skipped turn = %+v, want complete", last)
	}

	// Nobody wins, however many darts are thrown.
	st, err = PlayLog(Settings{}, ids, turn.Log{Entries: append(darts(1, 3), append(darts(2, 3), darts(1, 3)...)...), PlayerIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	if st.GameOver || st.WinnerID != nil || st.Round != 2 || current(t, st) != 2 {
		t.Errorf("after three turns: over %v, winner %v, round %d, up %d; want a running game in round 2 with player 2 up",
			st.GameOver, st.WinnerID, st.Round, current(t, st))
	}
}

func TestWaitsForTheTakeoutOnABoard(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	log := turn.Log{Entries: darts(1, 3), PlayerIDs: ids, WaitForTakeout: true}
	st, err := PlayLog(Settings{}, ids, log)
	if err != nil {
		t.Fatal(err)
	}
	if !st.WaitingForTakeout || current(t, st) != 1 {
		t.Errorf("waiting %v, up %d; want player 1's darts still in the board", st.WaitingForTakeout, current(t, st))
	}
	log.Entries = append(log.Entries, throw.Dart{Takeout: true})
	st, err = PlayLog(Settings{}, ids, log)
	if err != nil {
		t.Fatal(err)
	}
	if st.WaitingForTakeout || current(t, st) != 2 {
		t.Errorf("after the takeout: waiting %v, up %d; want player 2", st.WaitingForTakeout, current(t, st))
	}
}

func TestPartialVisitHistory(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	for _, tc := range []struct {
		name string
		end  throw.Dart
	}{
		{"early takeout", throw.Dart{Takeout: true}},
		{"departure", throw.Dart{PlayerID: 1, Leave: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := turn.Log{Entries: []throw.Dart{dart(1), tc.end}, PlayerIDs: ids, WaitForTakeout: true}
			st, err := PlayLog(Settings{}, ids, log)
			if err != nil {
				t.Fatal(err)
			}
			if len(st.Turns) != 1 || !st.Turns[0].Complete || len(st.Turns[0].Darts) != 1 || current(t, st) != 2 {
				t.Fatalf("want one completed visit and player 2 up: %+v", st)
			}
			data, err := json.Marshal(st.Turns[0])
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"player_id", "round", "darts", "complete"} {
				if _, ok := fields[name]; !ok {
					t.Errorf("missing %q in visit: %s", name, data)
				}
			}
			if len(fields) != 4 {
				t.Errorf("unexpected fields in free throw visit: %s", data)
			}
		})
	}
}

func TestOnePlayerGoesOnAlone(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	entries := append(darts(1, 3), throw.Dart{PlayerID: 2, Leave: true})
	st, err := PlayLog(Settings{}, ids, turn.Log{Entries: entries, PlayerIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	if got := current(t, st); got != 1 || !st.Records[2].Left {
		t.Errorf("up %d, player 2 left %v; want player 1 on alone", got, st.Records[2].Left)
	}
	entries = append(entries, darts(1, 3)...)
	st, err = PlayLog(Settings{}, ids, turn.Log{Entries: entries, PlayerIDs: ids})
	if err != nil {
		t.Fatal(err)
	}
	if got := current(t, st); got != 1 || st.Round != 3 {
		t.Errorf("up %d in round %d; want player 1 again in round 3", got, st.Round)
	}
}

func TestTheLastOneLeavingEndsIt(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	entries := []throw.Dart{{PlayerID: 2, Leave: true}, {PlayerID: 1, Leave: true}}
	if _, err := PlayLog(Settings{}, ids, turn.Log{Entries: entries, PlayerIDs: ids}); !errors.Is(err, turn.ErrTooFewLeft) {
		t.Errorf("both leave: %v, want ErrTooFewLeft", err)
	}
	if _, err := PlayLog(Settings{}, []int64{1}, turn.Log{Entries: []throw.Dart{{PlayerID: 1, Leave: true}}, PlayerIDs: []int64{1}}); !errors.Is(err, turn.ErrTooFewLeft) {
		t.Errorf("a single player leaves: %v, want ErrTooFewLeft", err)
	}
}

// At the round limit the game is over, without a winner.
func TestRoundLimit(t *testing.T) {
	t.Parallel()
	ids := []int64{1, 2}
	entries := append(darts(1, 3), darts(2, 3)...)
	st, err := PlayLog(Settings{}, ids, turn.Log{Entries: entries, PlayerIDs: ids, RoundLimit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !st.GameOver || st.WinnerID != nil || !st.Turns[len(st.Turns)-1].Complete {
		t.Errorf("over %v, winner %v; want the game over without a winner", st.GameOver, st.WinnerID)
	}
}
