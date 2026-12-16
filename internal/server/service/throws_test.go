package service

import (
	"context"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestTakeout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, _ := s.CreateGuest(ctx, anna, "Papa")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")

	g := x01Game(anna.PlayerID, guest.ID)
	g = withBoard(g, keller.ID)
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	current := func(v GameView) int64 { return *v.State.(x01.State).CurrentPlayerID }

	for range 3 {
		if v, err = s.AddDart(ctx, anna, id, t20); err != nil {
			t.Fatal(err)
		}
	}
	if !v.Common().WaitingForTakeout || current(v) != anna.PlayerID {
		t.Fatalf("after 3 darts: waiting=%v current=%d, want anna waiting", v.Common().WaitingForTakeout, current(v))
	}
	if _, err := s.AddDart(ctx, anna, id, t20); !errors.Is(err, turn.ErrWaitingForTakeout) {
		t.Errorf("fourth dart: got %v, want ErrWaitingForTakeout", err)
	}

	if v, err = s.Takeout(ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if v.Common().WaitingForTakeout || current(v) != guest.ID {
		t.Errorf("after takeout: waiting=%v current=%d, want the guest", v.Common().WaitingForTakeout, current(v))
	}
	// Another takeout without darts thrown changes nothing.
	if v, _ = s.Takeout(ctx, anna, id); len(v.Darts) != 4 {
		t.Errorf("empty takeout was recorded: %d log entries, want 3 darts and 1 takeout", len(v.Darts))
	}

	// Undo takes back the takeout first, then darts.
	if v, err = s.UndoDart(ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if !v.Common().WaitingForTakeout || len(v.Darts) != 3 {
		t.Errorf("after undo: waiting=%v entries=%d, want waiting with 3 darts", v.Common().WaitingForTakeout, len(v.Darts))
	}
	if v, _ = s.UndoDart(ctx, anna, id); len(v.Darts) != 2 || v.Common().WaitingForTakeout {
		t.Errorf("second undo: darts=%d waiting=%v, want 2 darts", len(v.Darts), v.Common().WaitingForTakeout)
	}

	// Without a board, the turn passes on right after the third dart (other players: these
	// two play already).
	oma, _ := s.CreateGuest(ctx, anna, "Oma")
	opa, _ := s.CreateGuest(ctx, anna, "Opa")
	free, _ := createGame(ctx, s, anna, x01Game(oma.ID, opa.ID), nil)
	for range 3 {
		v, _ = s.AddDart(ctx, anna, free.Game.ID, t20)
	}
	if v.Common().WaitingForTakeout || current(v) != opa.ID {
		t.Errorf("game without board: waiting=%v current=%d, want the guest", v.Common().WaitingForTakeout, current(v))
	}
}

func TestEditDart(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, _ := s.CreateGuest(ctx, anna, "Papa")
	g := x01Game(anna.PlayerID, guest.ID)
	g.Rules.(*x01.Settings).StartScore = 101
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	remaining := func(v GameView) uint64 { return v.State.(x01.State).Players[0].Remaining }
	single := func(n uint8) throw.Dart { return throw.Dart{Number: n, Segment: dartboard.Single} }

	// Anna throws T20, 1, 1: 39 left. Then the guest throws a 5.
	for _, d := range []throw.Dart{t20, single(1), single(1), single(5)} {
		if v, err = s.AddDart(ctx, anna, id, d); err != nil {
			t.Fatal(err)
		}
	}
	first, second := v.Darts[0].ID, v.Darts[1].ID

	// The second dart was a 19: 101 - 60 - 19 - 1 = 21 left.
	if v, err = s.EditDart(ctx, anna, id, second, single(19)); err != nil {
		t.Fatal(err)
	}
	if remaining(v) != 21 || v.Darts[1].Number != 19 || len(v.Darts) != 4 {
		t.Errorf("after correcting: %d left, darts %+v; want 21 left", remaining(v), v.Darts)
	}

	// The first dart was the bullseye: 101 - 50 - 19 - 1 = 31 left.
	if v, err = s.EditDart(ctx, anna, id, first, throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bullseye}); err != nil {
		t.Fatal(err)
	}
	if remaining(v) != 31 {
		t.Errorf("after second correction: %d left, want 31", remaining(v))
	}

	// A T20 as second dart overshoots (101 - 50 - 60 < 0): Anna's turn would end there and
	// her third dart would count for the guest. Refused, nothing changes.
	if _, err := s.EditDart(ctx, anna, id, second, t20); !errors.Is(err, ErrChangesThrowers) {
		t.Errorf("bust on the second dart: got %v, want ErrChangesThrowers", err)
	}
	if v, _ = s.Game(ctx, anna, id); remaining(v) != 31 {
		t.Errorf("refused correction changed the game: %d left", remaining(v))
	}

	if _, err := s.EditDart(ctx, anna, id, 999, t20); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown dart: got %v, want ErrNotFound", err)
	}
}

func TestDartPosition(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	g := x01Game(anna.PlayerID)
	g = withBoard(g, keller.ID)
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	x, y := 97.6, 21.0

	// The cameras' position is stored with the dart.
	seen := throw.Dart{Number: 13, Segment: dartboard.Outer, X: &x, Y: &y}
	if _, err := s.AddBoardDart(ctx, keller, seen); err != nil {
		t.Fatal(err)
	}
	// Darts entered by hand have none, even if one is given.
	if _, err := s.AddDart(ctx, anna, v.Game.ID, seen); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddBoardDart(ctx, keller, throw.Dart{Number: 1, Segment: dartboard.Outer, X: &x}); !errors.Is(err, ErrInvalid) {
		t.Errorf("only x: got %v, want ErrInvalid", err)
	}

	v, _ = s.Game(ctx, anna, v.Game.ID)
	camera, hand := v.Darts[0], v.Darts[1]
	if camera.X == nil || *camera.X != x || *camera.Y != y {
		t.Errorf("camera dart position = %v,%v, want %v,%v", camera.X, camera.Y, x, y)
	}
	if hand.X != nil || hand.Y != nil {
		t.Errorf("hand-entered dart has a position")
	}

	// A correction changes the field and keeps where the cameras saw the dart.
	v, err = s.EditDart(ctx, anna, v.Game.ID, camera.ID, throw.Dart{Number: 13, Segment: dartboard.Triple})
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Darts[0]; got.Segment != dartboard.Triple || got.X == nil || *got.X != x {
		t.Errorf("corrected dart = %+v, want T13 at the cameras' position", got)
	}
}

func TestDecideBullOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	papa, _ := s.CreateGuest(ctx, anna, "Papa")
	g := x01Game(anna.PlayerID, papa.ID)
	g.BullOff = true
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.DecideBullOff(ctx, anna, v.Game.ID, papa.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("decide without a tie: got %v, want ErrInvalid", err)
	}
	bull := throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bull}
	for range 2 {
		if _, err := s.AddDart(ctx, anna, v.Game.ID, bull); err != nil {
			t.Fatal(err)
		}
	}
	v, err = s.DecideBullOff(ctx, anna, v.Game.ID, papa.ID)
	if err != nil {
		t.Fatal(err)
	}
	st := v.State.(x01.State)
	if st.BullingOff || *st.CurrentPlayerID != papa.ID {
		t.Errorf("bulling off=%v current=%d, want Papa to start", st.BullingOff, *st.CurrentPlayerID)
	}
}

func TestOnlyOwnDartsAreCorrected(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	befriend(t, s, anna, ben)
	papa, _ := s.CreateGuest(ctx, anna, "Papa")

	v, err := createGame(ctx, s, anna, x01Game(anna.PlayerID, papa.ID), []string{"ben"})
	if err != nil {
		t.Fatal(err)
	}
	id := v.Game.ID
	if _, err := acceptGame(ctx, s, ben, id, nil); err != nil {
		t.Fatal(err)
	}
	for range 3 { // anna's visit, then papa's, so ben is up
		_, _ = s.AddDart(ctx, anna, id, t20)
	}
	for range 3 {
		_, _ = s.AddDart(ctx, anna, id, t20) // her guest's
	}
	if v, err = s.AddDart(ctx, ben, id, throw.Dart{Number: 5, Segment: dartboard.Single}); err != nil {
		t.Fatal(err)
	}
	annas, bens, papas := v.Darts[0], v.Darts[6], v.Darts[3]

	fix := throw.Dart{Number: 1, Segment: dartboard.Single}
	if _, err := s.EditDart(ctx, ben, id, annas.ID, fix); !errors.Is(err, ErrForbidden) {
		t.Errorf("ben corrects anna's dart: got %v, want ErrForbidden", err)
	}
	if _, err := s.EditDart(ctx, anna, id, bens.ID, fix); !errors.Is(err, ErrForbidden) {
		t.Errorf("anna corrects ben's dart: got %v, want ErrForbidden", err)
	}
	if _, err := s.EditDart(ctx, anna, id, papas.ID, fix); err != nil {
		t.Errorf("anna corrects her guest's dart: %v", err)
	}
	if _, err := s.EditDart(ctx, anna, id, annas.ID, fix); err != nil {
		t.Errorf("anna corrects her own dart: %v", err)
	}
	if got, _ := s.Game(ctx, ben, id); !got.MayEdit(6) || got.MayEdit(0) || !got.MayUndo() {
		t.Errorf("ben may edit his dart %v, anna's %v, undo %v; want true, false, true", got.MayEdit(6), got.MayEdit(0), got.MayUndo())
	}
}
