package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestGuestsBelongToTheirAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")

	guest, err := s.CreateGuest(ctx, anna, "Papa")
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"papa", " Papa ", "Anna"} {
		if _, err := s.CreateGuest(ctx, anna, name); !errors.Is(err, ErrGuestNameTaken) {
			t.Errorf("CreateGuest(%q) = %v, want ErrGuestNameTaken", name, err)
		}
	}

	players, _ := s.Players(ctx, anna)
	if len(players) != 2 || players[0].ID != anna.PlayerID || players[1].ID != guest.ID {
		t.Errorf("anna's players = %+v, want herself followed by her guest", players)
	}

	if _, err := s.CreateGame(ctx, ben, x01Game(), guest.ID, nil); !errors.Is(err, ErrInvalid) {
		t.Errorf("ben begins with anna's guest: got %v, want ErrInvalid", err)
	}
	v, err := s.CreateGame(ctx, ben, x01Game(), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	lobby := GameLobby(v.Game.ID)
	if err := s.AddPlayer(ctx, ben, lobby, guest.ID); !errors.Is(err, ErrInvalid) {
		t.Errorf("ben adds anna's guest: got %v, want ErrInvalid", err)
	}
	if err := s.AddPlayer(ctx, ben, lobby, anna.PlayerID); !errors.Is(err, ErrInvalid) {
		t.Errorf("ben adds anna without invitation: got %v, want ErrInvalid", err)
	}
	if err := s.Invite(ctx, ben, lobby, "nobody"); !isError[UnknownUserError](err) || !errors.Is(err, ErrInvalid) {
		t.Errorf("invite unknown user: got %v, want UnknownUserError wrapping ErrInvalid", err)
	}
	if err := s.Invite(ctx, ben, lobby, "Ben"); !errors.Is(err, ErrInviteSelf) {
		t.Errorf("invite yourself: got %v, want ErrInviteSelf", err)
	}
}

func TestBoards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben := register(t, s, "anna"), register(t, s, "ben")

	b, err := s.CreateBoard(ctx, anna, "Keller")
	if err != nil {
		t.Fatal(err)
	}

	g := x01Game(ben.PlayerID)
	g = withBoard(g, b.ID)
	if _, err := createGame(ctx, s, ben, g, nil); !errors.Is(err, ErrInvalid) {
		t.Errorf("ben uses anna's board: got %v, want ErrInvalid", err)
	}
	if err := s.DeleteBoard(ctx, ben, b.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("ben deletes anna's board: got %v, want ErrNotFound", err)
	}

	if boards, _ := s.Boards(ctx, anna); boards[0].LastUsedAt != nil {
		t.Errorf("unused board has LastUsedAt %v", boards[0].LastUsedAt)
	}
	g = x01Game(anna.PlayerID)
	g = withBoard(g, b.ID)
	created, err := createGame(ctx, s, anna, g, nil)
	if err != nil {
		t.Fatalf("anna uses her board: %v", err)
	}
	if boards, _ := s.Boards(ctx, anna); boards[0].LastUsedAt == nil || !boards[0].LastUsedAt.Equal(created.Game.CreatedAt) {
		t.Errorf("LastUsedAt = %v, want the game's creation %v", boards[0].LastUsedAt, created.Game.CreatedAt)
	}
}

func TestSetColor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")

	p, err := s.Player(ctx, anna)
	if err != nil || p.Color != "" {
		t.Fatalf("new player: color %q, %v; want none", p.Color, err)
	}
	if err := s.SetColor(ctx, anna, "pink"); err != nil {
		t.Fatal(err)
	}
	if p, _ = s.Player(ctx, anna); p.Color != "pink" || p.Accent() != "pink" {
		t.Errorf("color = %q, accent %q, want pink", p.Color, p.Accent())
	}
	if err := s.SetColor(ctx, anna, "plaid"); !errors.Is(err, ErrInvalid) {
		t.Errorf("unknown color: got %v, want ErrInvalid", err)
	}
	if err := s.SetColor(ctx, anna, ""); err != nil {
		t.Fatal(err)
	}
	if p, _ = s.Player(ctx, anna); p.Color != "" {
		t.Errorf("after reset: color %q, want none", p.Color)
	}
}

func TestGuestLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	var first int64
	for i := range MaxGuests {
		g, err := s.CreateGuest(ctx, anna, fmt.Sprintf("Guest %d", i))
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = g.ID
		}
	}
	if _, err := s.CreateGuest(ctx, anna, "One more"); !errors.Is(err, ErrTooManyGuests) {
		t.Errorf("one guest too many: got %v, want ErrTooManyGuests", err)
	}
	if err := s.DeleteGuest(ctx, anna, first); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateGuest(ctx, anna, "One more"); err != nil {
		t.Errorf("a guest after deleting one: %v", err)
	}
}
