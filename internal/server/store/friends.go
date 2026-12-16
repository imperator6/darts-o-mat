package store

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/skudra-go/ant"
)

// GetFriendship returns the friendship between two accounts in either direction.
func (store *Store) GetFriendship(ctx context.Context, a, b int64) (account.Friendship, error) {
	return oneDomain(databaseOf(store).Friendships.Where(betweenAccounts(a, b)).First(ctx))
}

func betweenAccounts(a, b int64) ant.Cond {
	f := friendshipCols
	return ant.Or(
		ant.And(ant.Eq(&f.RequesterID, a), ant.Eq(&f.AddresseeID, b)),
		ant.And(ant.Eq(&f.RequesterID, b), ant.Eq(&f.AddresseeID, a)),
	)
}

func (store *Store) CreateFriendship(ctx context.Context, f *account.Friendship) error {
	return databaseOf(store).Friendships.Insert(ctx, (*friendshipRow)(f))
}

// AcceptFriendship accepts a pending request, ErrNotFound if there is none.
func (store *Store) AcceptFriendship(ctx context.Context, requesterID, addresseeID int64) error {
	n, err := databaseOf(store).Friendships.Where(
		ant.Eq(&friendshipCols.RequesterID, requesterID),
		ant.Eq(&friendshipCols.AddresseeID, addresseeID),
		ant.Eq(&friendshipCols.Status, account.FriendshipPending),
	).Update(ctx, ant.Set(&friendshipCols.Status, account.FriendshipAccepted))
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteFriendship deletes the friendship or request between two accounts in either direction.
func (store *Store) DeleteFriendship(ctx context.Context, a, b int64) error {
	_, err := databaseOf(store).Friendships.Where(betweenAccounts(a, b)).Delete(ctx)
	return err
}

// ListFriendships returns all friendships and requests of an account.
func (store *Store) ListFriendships(ctx context.Context, accountID int64) ([]account.Friendship, error) {
	return list(ctx, databaseOf(store).Friendships.
		Where(ant.AnyOf(accountID, &friendshipCols.RequesterID, &friendshipCols.AddresseeID)).OrderBy(&friendshipCols.CreatedAt))
}

func (store *Store) GetAccounts(ctx context.Context, ids []int64) ([]account.Account, error) {
	return list(ctx, databaseOf(store).Accounts.Where(ant.In(&accountCols.ID, ids...)))
}
