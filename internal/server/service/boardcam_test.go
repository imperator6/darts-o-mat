package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/common/warning"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

func TestBoardCamera(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	verein, _ := s.CreateBoard(ctx, anna, "Verein")

	if _, err := s.CreateBoardToken(ctx, ben, keller.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("token for someone else's board: got %v, want ErrNotFound", err)
	}
	token, err := s.CreateBoardToken(ctx, anna, keller.ID)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.AuthenticateBoard(ctx, token)
	if err != nil || b.ID != keller.ID {
		t.Fatalf("authenticate board: got %+v, %v", b, err)
	}
	if _, err := s.AuthenticateBoard(ctx, "wrong"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("wrong token: got %v, want ErrUnauthenticated", err)
	}
	// A new token replaces the old one.
	if _, err := s.CreateBoardToken(ctx, anna, keller.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthenticateBoard(ctx, token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("replaced token: got %v, want ErrUnauthenticated", err)
	}

	if _, err := s.AddBoardDart(ctx, keller, t20); !errors.Is(err, ErrNoActiveGame) {
		t.Errorf("no game: got %v, want ErrNoActiveGame", err)
	}

	// Each game is of another player of anna's: a player plays one game at a time.
	papa, _ := s.CreateGuest(ctx, anna, "Papa")
	oma, _ := s.CreateGuest(ctx, anna, "Oma")
	onBoard := func(playerID, boardID int64, invite ...string) GameView {
		t.Helper()
		g := withBoard(x01Game(playerID), boardID)
		v, err := createGame(ctx, s, anna, g, invite)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	game := onBoard(anna.PlayerID, keller.ID)
	other := onBoard(papa.ID, verein.ID)
	befriend(t, s, anna, ben)
	id, err := s.AddBoardDart(ctx, keller, t20)
	if err != nil {
		t.Fatal(err)
	}
	if v := gameView(t, s, id); id != game.Game.ID || len(v.Darts) != 1 {
		t.Errorf("dart went to game %d with %d darts, want game %d with 1", id, len(v.Darts), game.Game.ID)
	}
	if g, _ := s.Game(ctx, anna, other.Game.ID); len(g.Darts) != 0 {
		t.Error("a game on another board got a dart")
	}

	// A new game takes the board at once, even while it waits for ben: the cameras'
	// darts go nowhere until ben accepts.
	waiting := onBoard(oma.ID, keller.ID, "ben")
	if _, err := s.AddBoardDart(ctx, keller, t20); !errors.Is(err, ErrNoActiveGame) {
		t.Errorf("dart while the new game waits: got %v, want ErrNoActiveGame", err)
	}
	if g, _ := s.Game(ctx, anna, game.Game.ID); g.HasBoard() {
		t.Error("the first game kept the board")
	}
	if _, err := acceptGame(ctx, s, ben, waiting.Game.ID, nil); err != nil {
		t.Fatal(err)
	}
	if id, err = s.AddBoardDart(ctx, keller, t20); err != nil || id != waiting.Game.ID || len(gameView(t, s, id).Darts) != 1 {
		t.Fatalf("dart after ben accepted: game %d, %v; want game %d with 1 dart", id, err, waiting.Game.ID)
	}

	// One dart stuck, two bounced off: pulling out completes the turn with misses.
	if id, err = s.BoardTakeout(ctx, keller); err != nil || id != waiting.Game.ID {
		t.Fatalf("takeout: game %d, %v; want game %d", id, err, waiting.Game.ID)
	}
	if v := gameView(t, s, id); len(v.Darts) != 4 || v.Darts[1].Segment != dartboard.Miss || v.Darts[2].Segment != dartboard.Miss || !v.Darts[3].Takeout {
		t.Errorf("after takeout: %d entries %+v, want the dart, 2 misses and the takeout", len(v.Darts), v.Darts)
	}
	// Nothing to pull out anymore: the log stays as it is.
	if _, err := s.BoardTakeout(ctx, keller); err != nil {
		t.Fatal(err)
	}
	v := gameView(t, s, id)
	if len(v.Darts) != 4 {
		t.Errorf("second takeout changed the log: %d entries", len(v.Darts))
	}
	if v.BoardNames[oma.ID] != "Keller" {
		t.Errorf("board names = %v, want Keller", v.BoardNames)
	}
}

func TestBoardWarnings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	v, err := createGame(ctx, s, anna, withBoard(x01Game(anna.PlayerID), keller.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	changes, stop := s.Subscribe(v.Game.ID)
	defer stop()
	pending := func() bool {
		select {
		case <-changes:
			return true
		default:
			return false
		}
	}
	report := func(warnings ...warning.Warning) []board.Board {
		t.Helper()
		b, err := s.store.GetBoard(ctx, keller.ID) // as auth.RequireBoard loads it
		if err != nil {
			t.Fatal(err)
		}
		if err := s.SetBoardWarnings(ctx, b, warnings); err != nil {
			t.Fatal(err)
		}
		g, err := s.Game(ctx, anna, v.Game.ID)
		if err != nil {
			t.Fatal(err)
		}
		return g.CameraWarnings
	}

	if w := report(); len(w) != 0 || pending() {
		t.Errorf("no warnings: boards %+v; want none and no notification", w)
	}
	missing := warning.CamerasMissing{Cameras: 3, Watching: 2}
	grid := warning.GridMismatch{Camera: "cam2"}
	if w := report(missing, grid); len(w) != 1 || !slices.Equal(w[0].Warnings, warning.List{missing, grid}) || !pending() {
		t.Errorf("two warnings: boards %+v; want Keller with both and a notification", w)
	}
	if report(missing, grid); pending() {
		t.Error("notified although nothing changed")
	}
	if w := report(); len(w) != 0 || !pending() {
		t.Errorf("warnings gone: boards %+v; want none and a notification", w)
	}

	tooMany := make(warning.List, MaxWarnings+1)
	for i := range tooMany {
		tooMany[i] = missing
	}
	for name, warnings := range map[string]warning.List{
		"too many":    tooMany,
		"long camera": {warning.GridMismatch{Camera: strings.Repeat("x", maxWarningSize)}},
		"no code":     {warning.Unknown{}},
	} {
		if err := s.SetBoardWarnings(ctx, keller, warnings); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v, want ErrInvalid", name, err)
		}
	}
}

// A camera dart while the game waits for the takeout, after the third dart or after a
// bust, doesn't count: the darts weren't pulled out yet.
func TestBoardDartBeforeTakeout(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, _ := s.CreateGuest(ctx, anna, "Papa")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	g := x01Game(anna.PlayerID, guest.ID)
	g.Rules.(*x01.Settings).StartScore = 50
	g = withBoard(g, keller.ID)
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}
	five := throw.Dart{Number: 5, Segment: dartboard.Single}
	for range 3 {
		if _, err := s.AddBoardDart(ctx, keller, five); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.AddBoardDart(ctx, keller, t20); !errors.Is(err, turn.ErrWaitingForTakeout) {
		t.Errorf("fourth camera dart: got %v, want ErrWaitingForTakeout", err)
	}
	if _, err := s.BoardTakeout(ctx, keller); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddBoardDart(ctx, keller, t20); err != nil { // the guest busts: 60 of 50
		t.Fatal(err)
	}
	for range 2 {
		if _, err := s.AddBoardDart(ctx, keller, t20); !errors.Is(err, turn.ErrWaitingForTakeout) {
			t.Errorf("camera dart after the bust: got %v, want ErrWaitingForTakeout", err)
		}
	}
	if _, err := s.BoardTakeout(ctx, keller); err != nil {
		t.Fatal(err)
	}
	if v = gameView(t, s, v.Game.ID); len(v.Darts) != 6 || *v.State.(x01.State).CurrentPlayerID != anna.PlayerID {
		t.Errorf("%d entries, current %d; want 3 darts, a takeout, the bust and a takeout, then anna", len(v.Darts), *v.State.(x01.State).CurrentPlayerID)
	}
}

// Pulling the darts out after a bust passes the turn on without adding misses.
func TestBoardTakeoutAfterBust(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	guest, _ := s.CreateGuest(ctx, anna, "Papa")
	keller, _ := s.CreateBoard(ctx, anna, "Keller")
	g := x01Game(anna.PlayerID, guest.ID)
	g.Rules.(*x01.Settings).StartScore = 40
	g = withBoard(g, keller.ID)
	v, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, _ = s.AddDart(ctx, anna, v.Game.ID, throw.Dart{Number: 5, Segment: dartboard.Single})
	if v, err = s.AddDart(ctx, anna, v.Game.ID, t20); err != nil { // bust
		t.Fatal(err)
	}
	if !v.Common().WaitingForTakeout || v.Common().DartsInTurn != 2 {
		t.Fatalf("after bust: waiting=%v darts=%d, want waiting after 2 darts", v.Common().WaitingForTakeout, v.Common().DartsInTurn)
	}
	if _, err := s.BoardTakeout(ctx, keller); err != nil {
		t.Fatal(err)
	}
	if v = gameView(t, s, v.Game.ID); len(v.Darts) != 3 || !v.Darts[2].Takeout || *v.State.(x01.State).CurrentPlayerID != guest.ID {
		t.Errorf("after takeout: %d entries, current %d; want 2 darts, the takeout and the guest's turn", len(v.Darts), *v.State.(x01.State).CurrentPlayerID)
	}
}
