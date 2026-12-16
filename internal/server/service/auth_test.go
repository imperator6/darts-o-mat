package service

import (
	"context"
	"errors"
	"testing"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"golang.org/x/crypto/bcrypt"
)

func TestAuth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)

	a := register(t, s, " Anna ")
	if a.Username != "anna" {
		t.Errorf("username = %q, want it normalized to anna", a.Username)
	}
	if _, err := s.Register(ctx, "ANNA", "", "", "password"); !errors.Is(err, account.ErrUsernameTaken) {
		t.Errorf("duplicate username: got %v, want account.ErrUsernameTaken", err)
	}
	if _, err := s.Register(ctx, "ben", "", "", "short"); !errors.Is(err, ErrInvalid) {
		t.Errorf("short password: got %v, want ErrInvalid", err)
	}

	if _, _, err := s.Login(ctx, "anna", "wrong-password"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("wrong password: got %v, want ErrUnauthenticated", err)
	}
	if _, _, err := s.Login(ctx, "nobody", "password"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("unknown user: got %v, want ErrUnauthenticated", err)
	}

	token, _, err := s.Login(ctx, "Anna", "password")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Authenticate(ctx, token)
	if err != nil || got.ID != a.ID {
		t.Fatalf("authenticate: got %v, %v", got, err)
	}
	if err := s.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(ctx, token); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("after logout: got %v, want ErrUnauthenticated", err)
	}

	// Only the admin (the first account) closes the registration.
	ben, err := s.Register(ctx, "ben", "", "", "password")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetRegistration(ctx, ben, false); !errors.Is(err, ErrForbidden) {
		t.Errorf("close registration as ben: got %v, want ErrForbidden", err)
	}
	if _, err := s.SiteStats(ctx, ben); !errors.Is(err, ErrForbidden) {
		t.Errorf("statistics of the server as ben: got %v, want ErrForbidden", err)
	}
	if stats, err := s.SiteStats(ctx, a); err != nil || stats.Accounts.Total != 2 {
		t.Errorf("statistics of the server: %d accounts, %v; want 2", stats.Accounts.Total, err)
	}
	if err := s.SetRegistration(ctx, a, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Register(ctx, "cara", "", "", "password"); !errors.Is(err, ErrRegistrationClosed) {
		t.Errorf("closed registration: got %v, want ErrRegistrationClosed", err)
	}
	// The setting is stored, not only kept in memory.
	if open, err := New(s.store, Options{PasswordCost: bcrypt.MinCost}).RegistrationOpen(ctx); err != nil || open {
		t.Errorf("registration after restart: open %v, %v; want closed", open, err)
	}
	if err := s.SetRegistration(ctx, a, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Register(ctx, "cara", "", "", "password"); err != nil {
		t.Errorf("reopened registration: %v", err)
	}
}

func TestEmail(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)

	// The email is optional when registering, and checked if given.
	if a, err := s.Register(ctx, "anna", "", "", "password"); err != nil || a.Email != "" {
		t.Fatalf("register without an email: %q, %v", a.Email, err)
	}
	for _, bad := range []string{"ben", "ben@", "@example.com", "ben@example", "Ben <ben@example.com>", "ben @example.com"} {
		if _, err := s.Register(ctx, "ben", bad, "", "password"); !errors.Is(err, account.ErrInvalidEmail) || !errors.Is(err, ErrInvalid) {
			t.Errorf("register with %q: got %v, want ErrInvalid wrapping ErrInvalidEmail", bad, err)
		}
	}
	ben, err := s.Register(ctx, "ben", " Ben@Example.com ", "", "password")
	if err != nil || ben.Email != "ben@example.com" {
		t.Fatalf("register with an email: %q, %v; want it normalized", ben.Email, err)
	}

	// An email belongs to one account; many accounts can have none.
	if _, err := s.Register(ctx, "cara", "BEN@example.com", "", "password"); !errors.Is(err, account.ErrEmailTaken) {
		t.Errorf("register with an email in use: got %v, want account.ErrEmailTaken", err)
	}
	if _, err := s.Register(ctx, "dora", "", "", "password"); err != nil {
		t.Errorf("a second account without an email: %v", err)
	}
	cara, _ := s.Register(ctx, "cara", "cara@example.com", "", "password")
	if _, err := s.SetEmail(ctx, cara, "ben@example.com"); !errors.Is(err, account.ErrEmailTaken) {
		t.Errorf("change to an email in use: got %v, want account.ErrEmailTaken", err)
	}
	if a, err := s.SetEmail(ctx, ben, "ben@example.com"); err != nil || a.Email != "ben@example.com" {
		t.Errorf("save your own email again: %q, %v", a.Email, err)
	}

	// It can be changed and removed in the settings; the account is stored with it.
	if _, err := s.SetEmail(ctx, ben, "nope"); !errors.Is(err, account.ErrInvalidEmail) {
		t.Errorf("change to an invalid email: got %v", err)
	}
	if a, err := s.SetEmail(ctx, ben, "Ben.New@example.org"); err != nil || a.Email != "ben.new@example.org" {
		t.Fatalf("change: %q, %v", a.Email, err)
	}
	if _, _, err := s.Login(ctx, "ben", "password"); err != nil {
		t.Errorf("login after changing the email: %v", err)
	}
	token, _, _ := s.Login(ctx, "ben", "password")
	if a, _ := s.Authenticate(ctx, token); a.Email != "ben.new@example.org" {
		t.Errorf("stored email = %q, want ben.new@example.org", a.Email)
	}
	if a, err := s.SetEmail(ctx, ben, ""); err != nil || a.Email != "" {
		t.Errorf("remove: %q, %v", a.Email, err)
	}
}

func TestChangePassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := newService(t)
	anna := register(t, s, "anna")
	here, _, err := s.Login(ctx, "anna", "password")
	if err != nil {
		t.Fatal(err)
	}
	elsewhere, _, _ := s.Login(ctx, "anna", "password")

	if err := s.ChangePassword(ctx, anna, "wrong", "new password", here); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("wrong current password: got %v, want ErrWrongPassword", err)
	}
	if err := s.ChangePassword(ctx, anna, "password", "short", here); !errors.Is(err, account.ErrInvalidPassword) {
		t.Errorf("short password: got %v, want ErrInvalidPassword", err)
	}
	if err := s.ChangePassword(ctx, anna, "password", "new password", here); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Authenticate(ctx, here); err != nil {
		t.Errorf("the session that changed it: %v, want it logged in", err)
	}
	if _, err := s.Authenticate(ctx, elsewhere); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("the other session: got %v, want ErrUnauthenticated", err)
	}
	if _, _, err := s.Login(ctx, "anna", "password"); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("login with the old password: got %v, want ErrUnauthenticated", err)
	}
	if _, _, err := s.Login(ctx, "anna", "new password"); err != nil {
		t.Errorf("login with the new password: %v", err)
	}
}
