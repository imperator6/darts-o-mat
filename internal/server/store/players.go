package store

import (
	"context"
	"slices"

	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/skudra-go/ant"
)

func (store *Store) StorePlayer(ctx context.Context, p *player.Player) error {
	return databaseOf(store).Players.Insert(ctx, (*playerRow)(p))
}

// SetPlayerColor stores a player's accent color, empty for the default.
func (store *Store) SetPlayerColor(ctx context.Context, playerID int64, color string) error {
	_, err := databaseOf(store).Players.Where(ant.Eq(&playerCols.ID, playerID)).Update(ctx, ant.Set(&playerCols.Color, color))
	return err
}

// ListPlayers returns the player of an account followed by its guests, without its bots
// (ListBots).
func (store *Store) ListPlayers(ctx context.Context, accountID, playerID int64) ([]player.Player, error) {
	return ant.Raw[player.Player](databaseOf(store), `SELECT * FROM players WHERE (id = ? OR guest_of = ?) AND NOT bot
		ORDER BY guest_of IS NOT NULL, id`, playerID, accountID).All(ctx)
}

// ListBots returns the bots of an account, oldest first.
func (store *Store) ListBots(ctx context.Context, accountID int64) ([]player.Player, error) {
	f := playerCols
	return list(ctx, databaseOf(store).Players.Where(ant.Eq(&f.GuestOf, &accountID), ant.Eq(&f.Bot, true)).OrderBy(&f.ID))
}

// GetPlayers returns the players with the ids, in their order; ids without a player
// are left out.
func (store *Store) GetPlayers(ctx context.Context, ids []int64) ([]player.Player, error) {
	result := []player.Player{}
	if len(ids) == 0 {
		return result, nil
	}
	found, err := list(ctx, databaseOf(store).Players.Where(ant.In(&playerCols.ID, ids...)))
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if i := slices.IndexFunc(found, func(p player.Player) bool { return p.ID == id }); i >= 0 {
			result = append(result, found[i])
		}
	}
	return result, nil
}

// PlayerAccounts returns the account of each player, by player ID: its own, or the one a
// guest belongs to. Deleted players belong to nobody and are left out.
func (store *Store) PlayerAccounts(ctx context.Context, playerIDs []int64) (map[int64]int64, error) {
	accounts := map[int64]int64{}
	if len(playerIDs) == 0 {
		return accounts, nil
	}
	type owner struct{ PlayerID, AccountID int64 }
	rows, err := ant.Raw[owner](store.db, `SELECT p.id AS player_id, COALESCE(p.guest_of,a.id) AS account_id
		FROM players p LEFT JOIN accounts a ON a.player_id=p.id
		WHERE p.id IN (?) AND COALESCE(p.guest_of,a.id) IS NOT NULL`, playerIDs).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		accounts[row.PlayerID] = row.AccountID
	}
	return accounts, nil
}
