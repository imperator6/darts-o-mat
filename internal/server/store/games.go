package store

import (
	"context"
	"errors"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/skudra-go/ant"
)

var ErrNotFound = errors.New("not found")

// CreateGame stores the game with its participants (in the order given, each with the
// board it throws on) and marks their boards as used.
func (store *Store) CreateGame(ctx context.Context, g *game.Game) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if err := saveSettings(ctx, tx, &g.Settings); err != nil {
			return err
		}
		if err := tx.Games.Insert(ctx, (*gameRow)(g)); err != nil {
			return err
		}
		for i := range g.Participants {
			p := &g.Participants[i]
			p.GameID, p.Position = g.ID, i
			if err := tx.GamePlayers.Insert(ctx, (*gamePlayerRow)(p)); err != nil {
				return err
			}
			if err := markBoardUsed(ctx, tx, p.BoardID, g.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

// markBoardUsed sets the time a board was last used, if there is one.
func markBoardUsed(ctx context.Context, tx *database, boardID *int64, at time.Time) error {
	if boardID == nil {
		return nil
	}
	_, err := tx.Boards.Where(ant.Eq(&boardCols.ID, *boardID)).Update(ctx, ant.Set(&boardCols.LastUsedAt, &at))
	return err
}

// loadParticipants fills in the participants of games, in throwing order.
func (db *database) loadParticipants(ctx context.Context, games []game.Game) error {
	if len(games) == 0 {
		return nil
	}
	index := make(map[int64]int, len(games))
	ids := make([]int64, len(games))
	for i, g := range games {
		index[g.ID], ids[i] = i, g.ID
	}
	rows, err := list(ctx, db.GamePlayers.Where(ant.In(&gamePlayerCols.GameID, ids...)).
		OrderBy(&gamePlayerCols.GameID).OrderBy(&gamePlayerCols.Position))
	if err != nil {
		return err
	}
	for _, r := range rows {
		games[index[r.GameID]].Participants = append(games[index[r.GameID]].Participants, r)
	}
	return nil
}

// scanGames runs the query and loads the participants and the mode settings of the games it found.
func (db *database) scanGames(ctx context.Context, q *ant.Query[gameRow]) ([]game.Game, error) {
	games, err := list(ctx, q)
	if err != nil {
		return nil, err
	}
	if err := db.loadParticipants(ctx, games); err != nil {
		return nil, err
	}
	settings := make([]*game.Settings, len(games))
	for i := range games {
		settings[i] = &games[i].Settings
	}
	return games, loadSettings(ctx, db, settings)
}

func (store *Store) GetGame(ctx context.Context, id int64) (game.Game, error) {
	db := databaseOf(store)
	games, err := db.scanGames(ctx, db.Games.Where(ant.Eq(&gameCols.ID, id)))
	if err != nil {
		return game.Game{}, err
	}
	if len(games) == 0 {
		return game.Game{}, ErrNotFound
	}
	return games[0], nil
}

// GetRematch returns the rematch of a game (game.Game.RematchOf), ErrNotFound if it has
// none.
func (store *Store) GetRematch(ctx context.Context, gameID int64) (game.Game, error) {
	db := databaseOf(store)
	games, err := db.scanGames(ctx, db.Games.Where(ant.Eq(&gameCols.RematchOf, &gameID)))
	if err != nil {
		return game.Game{}, err
	}
	if len(games) == 0 {
		return game.Game{}, ErrNotFound
	}
	return games[0], nil
}

// ListGames returns the most recent games with a player of the account (its own player
// or one of its guests), newest first. A limit of 0 returns all of them.
func (store *Store) ListGames(ctx context.Context, accountID, playerID int64, limit int) ([]game.Game, error) {
	db := databaseOf(store)
	q := db.Games.Where(db.gamesOf(accountID, playerID)).OrderByDesc(&gameCols.ID)
	if limit > 0 {
		q = q.Limit(limit)
	}
	return db.scanGames(ctx, q)
}

// ListGamesWithoutResults returns the games of ListGames that may still need their results
// stored (stats.Result), newest first: started, not aborted, and without a result in
// game_stats. Whether one is completed only its replay tells, so the caller still checks that.
func (store *Store) ListGamesWithoutResults(ctx context.Context, accountID, playerID int64) ([]game.Game, error) {
	db := databaseOf(store)
	stored := ant.SubOf(db.Results.Query(), &resultCols.GameID)
	return db.scanGames(ctx, db.Games.Where(
		db.gamesOf(accountID, playerID), ant.NotInSub(&gameCols.ID, stored),
		ant.IsNotNull(&gameCols.StartedAt), ant.IsNull(&gameCols.AbortedAt),
	).OrderByDesc(&gameCols.ID))
}

// gamesOf selects the IDs of the games with a player of the account: its own player or
// one of its guests.
func (db *database) gamesOf(accountID, playerID int64) ant.Cond {
	players := db.Players.Where(ant.Or(ant.Eq(&playerCols.ID, playerID), ant.Eq(&playerCols.GuestOf, &accountID)))
	seats := db.GamePlayers.Where(ant.InSub(&gamePlayerCols.PlayerID, ant.SubOf(players, &playerCols.ID)))
	return ant.InSub(&gameCols.ID, ant.SubOf(seats, &gamePlayerCols.GameID))
}

// ListUnfinishedGamesByBoard returns the games a player throws on the board in that may
// still be running, newest first: started (ready), not aborted and not completed. Whether
// one is over only its replay tells, so the caller still checks that; this only leaves
// out the games that can't be running, without replaying them.
func (store *Store) ListUnfinishedGamesByBoard(ctx context.Context, boardID int64) ([]game.Game, error) {
	db := databaseOf(store)
	on := db.GamePlayers.Where(ant.Eq(&gamePlayerCols.BoardID, &boardID))
	f := gameCols
	return db.scanGames(ctx, db.Games.Where(ant.InSub(&f.ID, ant.SubOf(on, &gamePlayerCols.GameID)),
		ant.IsNotNull(&f.StartedAt), ant.IsNull(&f.AbortedAt), ant.IsNull(&f.CompletedAt)).OrderByDesc(&f.ID))
}

// ListUnfinishedGamesByPlayer returns the games the player took a seat in (accepted) that
// may not be finished, newest first: in the lobby or running, neither aborted nor
// completed. Like ListUnfinishedGamesByBoard, the caller replays them to see which are over.
func (store *Store) ListUnfinishedGamesByPlayer(ctx context.Context, playerID int64) ([]game.Game, error) {
	db := databaseOf(store)
	seated := db.GamePlayers.Where(ant.Eq(&gamePlayerCols.PlayerID, playerID),
		ant.Eq(&gamePlayerCols.Status, game.InvitationAccepted))
	return db.scanGames(ctx, db.Games.Where(
		ant.InSub(&gameCols.ID, ant.SubOf(seated, &gamePlayerCols.GameID)),
		ant.IsNull(&gameCols.AbortedAt), ant.IsNull(&gameCols.CompletedAt),
	).OrderByDesc(&gameCols.ID))
}

// PlayingPlayers returns which of the players have a seat (accepted) in a running game:
// started, neither aborted nor completed. A game that is over but not completed yet still
// counts, as does one the player left; only a replay would tell those apart.
func (store *Store) PlayingPlayers(ctx context.Context, playerIDs []int64) ([]int64, error) {
	if len(playerIDs) == 0 {
		return []int64{}, nil
	}
	return ant.Raw[int64](store.db, `SELECT DISTINCT player_id FROM game_players
		WHERE player_id IN (?) AND status = ? AND game_id IN
		(SELECT id FROM games WHERE started_at IS NOT NULL AND aborted_at IS NULL AND completed_at IS NULL)`, playerIDs, game.InvitationAccepted).All(ctx)
}

// ListInvitedGames returns the games a player was invited to and hasn't answered yet,
// newest first.
func (store *Store) ListInvitedGames(ctx context.Context, playerID int64) ([]game.Game, error) {
	db := databaseOf(store)
	pending := db.GamePlayers.Where(ant.Eq(&gamePlayerCols.PlayerID, playerID),
		ant.Eq(&gamePlayerCols.Status, game.InvitationPending))
	return db.scanGames(ctx, db.Games.
		Where(ant.InSub(&gameCols.ID, ant.SubOf(pending, &gamePlayerCols.GameID))).OrderByDesc(&gameCols.ID))
}

// AcceptInvitation accepts the invitation of a player, who throws on the board if one is given.
func (store *Store) AcceptInvitation(ctx context.Context, gameID, playerID int64, boardID *int64) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		n, err := tx.GamePlayers.Where(ant.Eq(&gamePlayerCols.GameID, gameID), ant.Eq(&gamePlayerCols.PlayerID, playerID),
			ant.Eq(&gamePlayerCols.Status, game.InvitationPending)).
			Update(ctx, ant.Set(&gamePlayerCols.Status, game.InvitationAccepted), ant.Set(&gamePlayerCols.BoardID, boardID))
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return markBoardUsed(ctx, tx, boardID, time.Now())
	})
}

// SetParticipantBoard puts a player of a game on a board, or takes them off one with a
// nil board, and marks the board as used at that time.
func (store *Store) SetParticipantBoard(ctx context.Context, gameID, playerID int64, boardID *int64, at time.Time) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.GamePlayers.
			Where(ant.Eq(&gamePlayerCols.GameID, gameID),
				ant.Eq(&gamePlayerCols.PlayerID, playerID)).
			Update(ctx, ant.Set(&gamePlayerCols.BoardID, boardID)); err != nil {
			return err
		}
		return markBoardUsed(ctx, tx, boardID, at)
	})
}

// ReleaseBoard takes a board from the players of a game.
func (store *Store) ReleaseBoard(ctx context.Context, gameID, boardID int64) error {
	_, err := databaseOf(store).GamePlayers.
		Where(ant.Eq(&gamePlayerCols.GameID, gameID),
			ant.Eq(&gamePlayerCols.BoardID, &boardID)).
		Update(ctx, ant.Set(&gamePlayerCols.BoardID, nil))
	return err
}

// RemoveParticipant removes a player from a game that hasn't started (declined, withdrawn
// or left in the lobby). A game that nobody accepted is deleted with its invitations.
func (store *Store) RemoveParticipant(ctx context.Context, gameID, playerID int64) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		n, err := tx.GamePlayers.
			Where(ant.Eq(&gamePlayerCols.GameID, gameID),
				ant.Eq(&gamePlayerCols.PlayerID, playerID)).Delete(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		// Invitations to a game that nobody accepted (anymore) are worth nothing.
		accepted, err := tx.GamePlayers.Where(ant.Eq(&gamePlayerCols.GameID, gameID),
			ant.Eq(&gamePlayerCols.Status, game.InvitationAccepted)).Count(ctx)
		if err != nil || accepted > 0 {
			return err
		}
		if _, err := tx.GamePlayers.Where(ant.Eq(&gamePlayerCols.GameID, gameID)).Delete(ctx); err != nil {
			return err
		}
		g, err := tx.Games.Find(ctx, gameID)
		if err != nil {
			return err
		}
		if _, err = tx.Games.Where(ant.Eq(&gameCols.ID, gameID)).Delete(ctx); err != nil {
			return err
		}
		return deleteSettings(ctx, tx, g.Settings)
	})
}

// AbortGame marks a game as aborted.
func (store *Store) AbortGame(ctx context.Context, g *game.Game) error {
	_, err := databaseOf(store).Games.Where(ant.Eq(&gameCols.ID, g.ID)).Update(ctx, ant.Set(&gameCols.AbortedAt, g.AbortedAt))
	return err
}

// CompleteGame stores when a game was completed, unless that is stored already.
func (store *Store) CompleteGame(ctx context.Context, g *game.Game) error {
	_, err := databaseOf(store).Games.
		Where(ant.Eq(&gameCols.ID, g.ID),
			ant.IsNull(&gameCols.CompletedAt)).
		Update(ctx, ant.Set(&gameCols.CompletedAt, g.CompletedAt))
	return err
}

// ListGamesWithDartsSince returns the games of the account (a player of it, or a guest)
// that aren't completed or aborted and had a dart since the time; those are the ones that
// can have just finished.
func (store *Store) ListGamesWithDartsSince(ctx context.Context, accountID, playerID int64, since time.Time) ([]game.Game, error) {
	db := databaseOf(store)
	f := gameCols
	return db.scanGames(ctx, db.Games.Where(ant.IsNull(&f.CompletedAt), ant.IsNull(&f.AbortedAt),
		db.gamesOf(accountID, playerID), db.dartSince(since)))
}

// Correlate on game_id so the database can use darts_game_id.
func (db *database) dartSince(since time.Time) ant.Cond {
	return ant.Exists(db.Darts.
		Where(ant.Col(&dartCols.GameID).EqExpr(ant.Col(&gameCols.ID)), ant.Gt(&dartCols.CreatedAt, since)))
}

// StartGame stores when the game started and its throwing order (g.Participants).
func (store *Store) StartGame(ctx context.Context, g *game.Game) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.Games.
			Where(ant.Eq(&gameCols.ID, g.ID)).
			Update(ctx, ant.Set(&gameCols.StartedAt, g.StartedAt)); err != nil {
			return err
		}
		for i := range g.Participants {
			g.Participants[i].Position = i
			if _, err := tx.GamePlayers.Where(ant.Eq(&gamePlayerCols.GameID, g.ID),
				ant.Eq(&gamePlayerCols.PlayerID, g.Participants[i].PlayerID)).
				Update(ctx, ant.Set(&gamePlayerCols.Position, i)); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetBullOffCloser stores who the players found closer when bulling off ended in a tie.
func (store *Store) SetBullOffCloser(ctx context.Context, g *game.Game) error {
	_, err := databaseOf(store).Games.
		Where(ant.Eq(&gameCols.ID, g.ID)).
		Update(ctx, ant.Set(&gameCols.BullOffCloser, g.BullOffCloser))
	return err
}

func (store *Store) AddDart(ctx context.Context, d *throw.Dart) error {
	return databaseOf(store).Darts.Insert(ctx, (*dartRow)(d))
}

// ListDarts returns a game's log, darts and takeouts, in the order they happened.
func (store *Store) ListDarts(ctx context.Context, gameID int64) ([]throw.Dart, error) {
	return list(ctx, databaseOf(store).Darts.Where(ant.Eq(&dartCols.GameID, gameID)).OrderBy(&dartCols.ID))
}

// DeleteLastDart removes the most recent entry of a game's log (a dart or a takeout),
// ErrNotFound if there is none.
func (store *Store) DeleteLastDart(ctx context.Context, gameID int64) error {
	n, err := ant.Raw[any](store.db, "DELETE FROM darts WHERE id = (SELECT MAX(id) FROM darts WHERE game_id = ?)", gameID).Exec(ctx)
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateDart changes what a dart hit.
func (store *Store) UpdateDart(ctx context.Context, d *throw.Dart) error {
	f := dartCols
	n, err := databaseOf(store).Darts.
		Where(ant.Eq(&f.ID, d.ID),
			ant.Eq(&f.GameID, d.GameID)).
		Update(ctx, ant.Set(&f.Number, d.Number), ant.Set(&f.Segment, d.Segment))
	if err != nil {
		return err
	}

	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// AddParticipant adds a player to a game in the lobby, invited or accepted (p.Status), as
// the last so far, on the board if one is given.
func (store *Store) AddParticipant(ctx context.Context, gameID int64, p game.Participant) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		last, err := one(ant.Raw[int](tx, "SELECT COALESCE(MAX(place), -1) FROM game_players WHERE game_id = ?", gameID).First(ctx))
		if err != nil {
			return err
		}
		p.GameID, p.Position = gameID, last+1
		if err := tx.GamePlayers.Insert(ctx, (*gamePlayerRow)(&p)); err != nil {
			return err
		}
		return markBoardUsed(ctx, tx, p.BoardID, time.Now())
	})
}

// ListOpenGames returns the games open for strangers that haven't started, newest first.
func (store *Store) ListOpenGames(ctx context.Context) ([]game.Game, error) {
	db := databaseOf(store)
	f := gameCols
	return db.scanGames(ctx, db.Games.
		Where(ant.Gt(&f.Seats, 0),
			ant.IsNull(&f.StartedAt),
			ant.IsNull(&f.AbortedAt)).OrderByDesc(&f.ID))
}

// ListTimedGames returns the games whose turns have a timer (a time limit, or a bot
// throwing) that aren't aborted and started or had a dart since the time.
func (store *Store) ListTimedGames(ctx context.Context, since time.Time) ([]game.Game, error) {
	db := databaseOf(store)
	f := gameCols
	bots := db.GamePlayers.
		Where(ant.Col(&gamePlayerCols.GameID).EqExpr(ant.Col(&f.ID)), ant.Gt(&gamePlayerCols.BotSpreadUM, 0))
	return db.scanGames(ctx, db.Games.Where(
		ant.Or(ant.Gt(&f.TurnSeconds, 0), ant.Exists(bots)), ant.IsNull(&f.AbortedAt),
		ant.Or(ant.Gt(&f.StartedAt, &since), db.dartSince(since))))
}

// LastBotSpread returns the spread in µm of the account's bot that last took a seat in a
// game of the mode, 0 if none of its bots ever played the mode. It picks the bots first
// and finds their seats by the index game_players_player_id, so it reads only the seats of
// the account's bots, not every seat.
func (store *Store) LastBotSpread(ctx context.Context, accountID int64, mode game.Mode) (int, error) {
	spread, err := ant.Raw[int](store.db, `SELECT p.bot_spread_um FROM game_players p JOIN games g ON g.id=p.game_id
		WHERE p.player_id IN (SELECT id FROM players WHERE guest_of = ? AND bot) AND g.mode = ?
		ORDER BY p.created_at DESC,p.game_id DESC,p.place DESC LIMIT 1`, accountID, mode).First(ctx)
	if errors.Is(err, ant.ErrNotFound) {
		return 0, nil
	}
	return one(spread, err)
}
