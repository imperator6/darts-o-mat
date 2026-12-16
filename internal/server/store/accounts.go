package store

import (
	"context"
	"errors"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/skudra-go/ant"
)

// CreateAccount stores the account together with its player; the first account becomes the
// admin.
func (store *Store) CreateAccount(ctx context.Context, a *account.Account, p *player.Player) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		exists, err := tx.Accounts.Where(ant.Eq(&accountCols.Username, a.Username)).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			return account.ErrUsernameTaken
		}
		if taken, err := emailTaken(ctx, tx, a.Email, 0); err != nil {
			return err
		} else if taken {
			return account.ErrEmailTaken
		}

		// The first account is the admin.
		others, err := tx.Accounts.Exists(ctx)
		if err != nil {
			return err
		}
		a.Admin = !others

		if err := tx.Players.Insert(ctx, (*playerRow)(p)); err != nil {
			return err
		}
		a.PlayerID = p.ID
		return tx.Accounts.Insert(ctx, (*accountRow)(a))
	})
}

// emailTaken reports whether an account other than the one with the ID has the email; an
// empty email is never taken.
func emailTaken(ctx context.Context, tx *database, email string, id int64) (bool, error) {
	if email == "" {
		return false, nil
	}
	return tx.Accounts.Where(ant.Eq(&accountCols.Email, email),
		ant.Ne(&accountCols.ID, id)).Exists(ctx)
}

// SetEmail stores the email of an account, account.ErrEmailTaken if another account has it.
func (store *Store) SetEmail(ctx context.Context, id int64, email string) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if taken, err := emailTaken(ctx, tx, email, id); err != nil {
			return err
		} else if taken {
			return account.ErrEmailTaken
		}
		_, err := tx.Accounts.Where(ant.Eq(&accountCols.ID, id)).Update(ctx, ant.Set(&accountCols.Email, email))
		return err
	})
}

// OtherAdmin says whether an account other than the given one is an admin.
func (store *Store) OtherAdmin(ctx context.Context, accountID int64) (bool, error) {
	return databaseOf(store).Accounts.Where(ant.Eq(&accountCols.Admin, true), ant.Ne(&accountCols.ID, accountID)).Exists(ctx)
}

// ListAdmins returns the admins, by username.
func (store *Store) ListAdmins(ctx context.Context) ([]account.Account, error) {
	return list(ctx, databaseOf(store).Accounts.Where(ant.Eq(&accountCols.Admin, true)).OrderBy(&accountCols.Username))
}

// ListAccounts returns up to limit accounts, the newest first; with a search only those
// whose username or email contains it.
func (store *Store) ListAccounts(ctx context.Context, search string, limit int) ([]account.Account, error) {
	f := accountCols
	q := databaseOf(store).Accounts.Query().OrderByDesc(&f.CreatedAt).OrderByDesc(&f.ID).Limit(limit)
	if search != "" {
		q = q.Where(ant.Or(ant.Contains(&f.Username, search), ant.Contains(&f.Email, search)))
	}
	return list(ctx, q)
}

// SetDisabled disables an account, which ends its sessions, or enables it again;
// account.ErrAdminAccount for disabling an admin, checked in the update, so a role given
// meanwhile counts.
func (store *Store) SetDisabled(ctx context.Context, id int64, disabled bool) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		q := tx.Accounts.Where(ant.Eq(&accountCols.ID, id))
		if disabled {
			q = q.Where(ant.Eq(&accountCols.Admin, false))
		}
		n, err := q.Update(ctx, ant.Set(&accountCols.Disabled, disabled))
		if err != nil {
			return err
		}
		if n == 0 {
			return account.ErrAdminAccount
		}
		if !disabled {
			return nil
		}
		_, err = tx.Sessions.Where(ant.Eq(&sessionCols.AccountID, id)).Delete(ctx)
		return err
	})
}

// SetAdmin gives an account the admin role or takes it away; account.ErrLastAdmin if it is the
// last admin.
func (store *Store) SetAdmin(ctx context.Context, id int64, admin bool) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if !admin {
			if err := keepAdmin(ctx, tx, id); err != nil {
				return err
			}
		}
		_, err := tx.Accounts.Where(ant.Eq(&accountCols.ID, id)).Update(ctx, ant.Set(&accountCols.Admin, admin))
		return err
	})
}

// keepAdmin returns account.ErrLastAdmin if the account is the only admin, before the
// transaction takes the role from it or deletes it. On PostgreSQL it locks the admins' rows
// (in the order of their IDs, so two transactions don't deadlock): a second transaction
// waits and then no longer counts the admin the first one took away, so two admins can't
// each take away one of the last two. SQLite has one connection, its transactions don't
// overlap.
func keepAdmin(ctx context.Context, tx *database, id int64) error {
	q := tx.Accounts.Where(ant.Eq(&accountCols.Admin, true)).OrderBy(&accountCols.ID)
	if tx.Dialect().Name() == "postgres" {
		q = q.ForUpdate()
	}
	admins, err := ant.Pluck(ctx, q, &accountCols.ID)
	if err != nil {
		return err
	}
	if len(admins) == 1 && admins[0] == id {
		return account.ErrLastAdmin
	}
	return nil
}

func (store *Store) GetAccount(ctx context.Context, id int64) (account.Account, error) {
	return oneDomain(databaseOf(store).Accounts.Where(ant.Eq(&accountCols.ID, id)).First(ctx))
}

func (store *Store) GetAccountByUsername(ctx context.Context, username string) (account.Account, error) {
	return oneDomain(databaseOf(store).Accounts.Where(ant.Eq(&accountCols.Username, username)).First(ctx))
}

// CreateSession stores a new session and deletes the sessions of all accounts that expired
// by now: their cookies are gone with them, so no request would ever delete them.
func (store *Store) CreateSession(ctx context.Context, s *account.Session, now time.Time) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.Sessions.Where(ant.Lte(&sessionCols.ExpiresAt, now)).Delete(ctx); err != nil {
			return err
		}
		return tx.Sessions.Insert(ctx, (*sessionRow)(s))
	})
}

// GetSession returns the session with the token hash, ErrNotFound if it doesn't exist or is expired.
func (store *Store) GetSession(ctx context.Context, tokenHash string) (account.Session, error) {
	s, err := oneDomain(databaseOf(store).Sessions.Find(ctx, tokenHash))
	if err != nil {
		return s, err
	}
	if time.Now().After(s.ExpiresAt) {
		_ = store.DeleteSession(ctx, tokenHash)
		return s, ErrNotFound
	}
	return s, nil
}

// SetPassword stores the password hash of an account and ends its sessions except the one
// with keepTokenHash.
func (store *Store) SetPassword(ctx context.Context, id int64, hash, keepTokenHash string) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.Accounts.
			Where(ant.Eq(&accountCols.ID, id)).
			Update(ctx, ant.Set(&accountCols.PasswordHash, hash)); err != nil {
			return err
		}
		_, err := tx.Sessions.
			Where(ant.Eq(&sessionCols.AccountID, id), ant.Ne(&sessionCols.TokenHash, keepTokenHash)).Delete(ctx)
		return err
	})
}

func (store *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := databaseOf(store).Sessions.Where(ant.Eq(&sessionCols.TokenHash, tokenHash)).Delete(ctx)
	return err
}

// SetLanguage stores the language of an account's web interface.
func (store *Store) SetLanguage(ctx context.Context, a *account.Account) error {
	_, err := databaseOf(store).Accounts.
		Where(ant.Eq(&accountCols.ID, a.ID)).
		Update(ctx, ant.Set(&accountCols.Language, a.Language))
	return err
}

// notFound translates ant.ErrNotFound into ErrNotFound.
func notFound(err error) error {
	if errors.Is(err, ant.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

// SetInvisible stores whether the account hides from its friends that it is online.
func (store *Store) SetInvisible(ctx context.Context, a *account.Account) error {
	_, err := databaseOf(store).Accounts.
		Where(ant.Eq(&accountCols.ID, a.ID)).
		Update(ctx, ant.Set(&accountCols.Invisible, a.Invisible))
	return err
}

// SetLastSeen stores when the account was last online.
func (store *Store) SetLastSeen(ctx context.Context, accountID int64, t time.Time) error {
	_, err := databaseOf(store).Accounts.
		Where(ant.Eq(&accountCols.ID, accountID)).
		Update(ctx, ant.Set(&accountCols.LastSeenAt, &t))
	return err
}

// LastSeen returns when the accounts were last online, by account ID; an account that
// never was is missing.
func (store *Store) LastSeen(ctx context.Context, accountIDs []int64) (map[int64]time.Time, error) {
	seen := map[int64]time.Time{}
	if len(accountIDs) == 0 {
		return seen, nil
	}
	accounts, err := ant.Raw[account.Account](databaseOf(store), "SELECT id,last_seen_at FROM accounts WHERE id IN (?) AND last_seen_at IS NOT NULL", accountIDs).All(ctx)
	for _, a := range accounts {
		seen[a.ID] = *a.LastSeenAt
	}
	return seen, err
}
