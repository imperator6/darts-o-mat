package service

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
)

func TestFriends(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna, ben, cara := register(t, s, "anna"), register(t, s, "ben"), register(t, s, "cara")

	v, err := s.CreateGame(ctx, anna, x01Game(), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	lobby := GameLobby(v.Game.ID)
	if err := s.Invite(ctx, anna, lobby, "ben"); !isError[NotFriendError](err) {
		t.Errorf("invite before befriending: got %v, want NotFriendError", err)
	}

	if err := s.RequestFriend(ctx, anna, "Ben"); err != nil {
		t.Fatal(err)
	}
	if err := s.RequestFriend(ctx, anna, "ben"); !errors.Is(err, ErrAlreadyFriends) {
		t.Errorf("second request: got %v, want ErrAlreadyFriends", err)
	}
	if err := s.RequestFriend(ctx, anna, "anna"); !errors.Is(err, ErrInvalid) {
		t.Errorf("befriend yourself: got %v, want ErrInvalid", err)
	}
	if err := s.RequestFriend(ctx, anna, "nobody"); !isError[UnknownUserError](err) {
		t.Errorf("unknown user: got %v, want UnknownUserError", err)
	}

	annas, _ := s.Friends(ctx, anna)
	bens, _ := s.Friends(ctx, ben)
	if len(annas.Outgoing) != 1 || annas.Outgoing[0].Username != "ben" || len(bens.Incoming) != 1 || bens.Incoming[0].Username != "anna" {
		t.Fatalf("pending request: anna %+v, ben %+v", annas, bens)
	}
	if err := s.Invite(ctx, anna, lobby, "ben"); !isError[NotFriendError](err) {
		t.Errorf("invite with pending request: got %v, want NotFriendError", err)
	}
	if err := s.AcceptFriend(ctx, anna, ben.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("requester accepts own request: got %v, want ErrNotFound", err)
	}

	// Ben requesting back accepts Anna's request.
	if err := s.RequestFriend(ctx, ben, "anna"); err != nil {
		t.Fatal(err)
	}
	annas, _ = s.Friends(ctx, anna)
	if len(annas.Friends) != 1 || annas.Friends[0].Name != "ben" || len(annas.Outgoing) != 0 {
		t.Fatalf("after mutual request: %+v", annas)
	}
	if err := s.Invite(ctx, anna, lobby, "ben"); err != nil {
		t.Errorf("invite friend: %v", err)
	}
	if err := s.Invite(ctx, anna, lobby, "cara"); !isError[NotFriendError](err) {
		t.Errorf("invite stranger: got %v, want NotFriendError", err)
	}

	if err := s.RemoveFriend(ctx, ben, anna.ID); err != nil {
		t.Fatal(err)
	}
	if annas, _ = s.Friends(ctx, anna); len(annas.Friends) != 0 {
		t.Errorf("after removing: %+v", annas)
	}
	// The game they already share stays.
	if games, _ := s.ListGames(ctx, ben, 10); len(games) != 1 {
		t.Errorf("ben's games after unfriending = %d, want 1", len(games))
	}

	// Declining a request removes it.
	_ = s.RequestFriend(ctx, cara, "anna")
	if err := s.RemoveFriend(ctx, anna, cara.ID); err != nil {
		t.Fatal(err)
	}
	if caras, _ := s.Friends(ctx, cara); len(caras.Outgoing) != 0 {
		t.Errorf("cara's request after anna declined: %+v", caras)
	}
}

func TestFriendLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	others := make([]account.Account, MaxFriends)
	for i := range others {
		others[i] = register(t, s, fmt.Sprintf("user%d", i))
	}
	register(t, s, "ben")
	cara := register(t, s, "cara")

	// Half of them friends, the others asked: all but the last count.
	for i, o := range others[:MaxFriends-1] {
		if i%2 == 0 {
			befriend(t, s, anna, o)
		} else if err := s.RequestFriend(ctx, anna, o.Username); err != nil {
			t.Fatal(err)
		}
	}
	// Requests anna received don't count.
	if err := s.RequestFriend(ctx, cara, "anna"); err != nil {
		t.Fatal(err)
	}
	last := others[MaxFriends-1]
	if err := s.RequestFriend(ctx, anna, last.Username); err != nil {
		t.Fatalf("the last request: %v", err)
	}

	if err := s.RequestFriend(ctx, anna, "ben"); !errors.Is(err, ErrTooManyFriends) {
		t.Errorf("one request too many: got %v, want ErrTooManyFriends", err)
	}
	if err := s.AcceptFriend(ctx, anna, cara.ID); !errors.Is(err, ErrTooManyFriends) {
		t.Errorf("accepting one too many: got %v, want ErrTooManyFriends", err)
	}
	if err := s.RequestFriend(ctx, anna, "cara"); !errors.Is(err, ErrTooManyFriends) {
		t.Errorf("asking back one too many: got %v, want ErrTooManyFriends", err)
	}
	// The limit is the accepting side's: the last one has room for anna.
	if err := s.AcceptFriend(ctx, last, anna.ID); err != nil {
		t.Errorf("accepting anna's request: %v", err)
	}

	if err := s.RemoveFriend(ctx, anna, last.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.AcceptFriend(ctx, anna, cara.ID); err != nil {
		t.Errorf("accepting after removing a friend: %v", err)
	}
}
