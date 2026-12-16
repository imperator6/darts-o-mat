package store

import (
	"context"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/skudra-go/ant"
)

// AnonymizePlayer deletes a player: no name, no longer a guest of an account. Their
// games and darts stay, see player.Player.DeletedAt.
func (store *Store) AnonymizePlayer(ctx context.Context, id int64) error {
	return anonymize(ctx, databaseOf(store), ant.Eq(&playerCols.ID, id))
}

func anonymize(ctx context.Context, db *database, who ant.Cond) error {
	f := playerCols
	now := time.Now()
	_, err := db.Players.
		Where(who,
			ant.IsNull(&f.DeletedAt)).
		Update(ctx, ant.Set(&f.Name, ""), ant.Set(&f.GuestOf, nil), ant.Set(&f.DeletedAt, &now))
	return err
}

// DeleteAccount deletes an account with what only it needs: its login, sessions,
// friendships and requests, boards with their camera tokens, the settings of its last
// games. Its player and its guests are anonymized (AnonymizePlayer). Games and tournaments stay as they are. The last admin
// can't be deleted (account.ErrLastAdmin).
func (store *Store) DeleteAccount(ctx context.Context, a account.Account) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if err := keepAdmin(ctx, tx, a.ID); err != nil {
			return err
		}
		if err := anonymize(ctx, tx, ant.Eq(&playerCols.GuestOf, &a.ID)); err != nil {
			return err
		}
		if err := anonymize(ctx, tx, ant.Eq(&playerCols.ID, a.PlayerID)); err != nil {
			return err
		}
		if _, err := tx.Sessions.Where(ant.Eq(&sessionCols.AccountID, a.ID)).Delete(ctx); err != nil {
			return err
		}
		if _, err := tx.Friendships.
			Where(ant.Or(ant.Eq(&friendshipCols.RequesterID, a.ID),
				ant.Eq(&friendshipCols.AddresseeID, a.ID))).Delete(ctx); err != nil {
			return err
		}
		if _, err := tx.LastSettings.Where(ant.Eq(&lastSettingsCols.AccountID, a.ID)).Delete(ctx); err != nil {
			return err
		}
		boards := tx.Boards.Where(ant.Eq(&boardCols.AccountID, a.ID))
		if _, err := tx.BoardTokens.
			Where(ant.InSub(&boardTokenCols.BoardID, ant.SubOf(boards, &boardCols.ID))).Delete(ctx); err != nil {
			return err
		}
		if _, err := tx.Boards.Where(ant.Eq(&boardCols.AccountID, a.ID)).Delete(ctx); err != nil {
			return err
		}
		_, err := tx.Accounts.Where(ant.Eq(&accountCols.ID, a.ID)).Delete(ctx)
		return err
	})
}
