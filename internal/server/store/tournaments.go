package store

import (
	"context"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/skudra-go/ant"
)

// CreateTournament stores the tournament with its participants, in the order given.
func (store *Store) CreateTournament(ctx context.Context, t *tournament.Tournament) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if err := saveSettings(ctx, tx, &t.Settings); err != nil {
			return err
		}
		if err := tx.Tournaments.Insert(ctx, (*tournamentRow)(t)); err != nil {
			return err
		}
		for i := range t.Participants {
			p := &t.Participants[i]
			p.TournamentID, p.Position = t.ID, i
			if err := tx.TournamentPlayers.Insert(ctx, (*tournamentPlayerRow)(p)); err != nil {
				return err
			}
			if err := markBoardUsed(ctx, tx, p.BoardID, t.CreatedAt); err != nil {
				return err
			}
		}
		return nil
	})
}

// scanTournaments runs the query and loads the participants and the mode settings of the tournaments it found.
func (db *database) scanTournaments(ctx context.Context, q *ant.Query[tournamentRow]) ([]tournament.Tournament, error) {
	ts, err := list(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(ts) == 0 {
		return ts, nil
	}
	index := make(map[int64]int, len(ts))
	ids := make([]int64, len(ts))
	for i, t := range ts {
		index[t.ID], ids[i] = i, t.ID
	}
	rows, err := list(ctx, db.TournamentPlayers.Where(ant.In(&tournamentPlayerCols.TournamentID, ids...)).
		OrderBy(&tournamentPlayerCols.TournamentID).OrderBy(&tournamentPlayerCols.Position))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		ts[index[r.TournamentID]].Participants = append(ts[index[r.TournamentID]].Participants, r)
	}
	settings := make([]*game.Settings, len(ts))
	for i := range ts {
		settings[i] = &ts[i].Settings
	}
	return ts, loadSettings(ctx, db, settings)
}

func (store *Store) GetTournament(ctx context.Context, id int64) (tournament.Tournament, error) {
	db := databaseOf(store)
	ts, err := db.scanTournaments(ctx, db.Tournaments.Where(ant.Eq(&tournamentCols.ID, id)))
	if err != nil {
		return tournament.Tournament{}, err
	}
	if len(ts) == 0 {
		return tournament.Tournament{}, ErrNotFound
	}
	return ts[0], nil
}

// ListTournaments returns the tournaments with a player of the account (its own player
// or one of its guests), newest first. A limit of 0 returns all of them.
func (store *Store) ListTournaments(ctx context.Context, accountID, playerID int64, limit int) ([]tournament.Tournament, error) {
	db := databaseOf(store)
	q := db.Tournaments.Where(db.tournamentsOf(accountID, playerID)).OrderByDesc(&tournamentCols.ID)
	if limit > 0 {
		q = q.Limit(limit)
	}
	return db.scanTournaments(ctx, q)
}

// ListTournamentsWithoutResults returns the tournaments of ListTournaments that may still
// need their results stored (stats.TournamentResult), newest first: started, not aborted,
// and without a result in tournament_stats. Whether one is completed its games tell, so the
// caller still checks that.
func (store *Store) ListTournamentsWithoutResults(ctx context.Context, accountID, playerID int64) ([]tournament.Tournament, error) {
	db := databaseOf(store)
	stored := ant.SubOf(db.TournamentResults.Query(), &tournamentResultCols.TournamentID)
	return db.scanTournaments(ctx, db.Tournaments.Where(
		db.tournamentsOf(accountID, playerID), ant.NotInSub(&tournamentCols.ID, stored),
		ant.IsNotNull(&tournamentCols.StartedAt), ant.IsNull(&tournamentCols.AbortedAt),
	).OrderByDesc(&tournamentCols.ID))
}

// tournamentsOf selects the IDs of the tournaments with a player of the account: its own
// player or one of its guests.
func (db *database) tournamentsOf(accountID, playerID int64) ant.Cond {
	players := db.Players.Where(ant.Or(ant.Eq(&playerCols.ID, playerID), ant.Eq(&playerCols.GuestOf, &accountID)))
	seats := db.TournamentPlayers.
		Where(ant.InSub(&tournamentPlayerCols.PlayerID, ant.SubOf(players, &playerCols.ID)))
	return ant.InSub(&tournamentCols.ID, ant.SubOf(seats, &tournamentPlayerCols.TournamentID))
}

// ListUnfinishedTournamentsByPlayer returns the tournaments the player took a seat in
// (accepted) and didn't leave that are neither aborted nor completed, newest first. Whether
// one is over its games tell, so the caller still checks that.
func (store *Store) ListUnfinishedTournamentsByPlayer(ctx context.Context, playerID int64) ([]tournament.Tournament, error) {
	db := databaseOf(store)
	seated := db.TournamentPlayers.Where(ant.Eq(&tournamentPlayerCols.PlayerID, playerID),
		ant.Eq(&tournamentPlayerCols.Status, game.InvitationAccepted), ant.IsNull(&tournamentPlayerCols.LeftAt))
	return db.scanTournaments(ctx, db.Tournaments.Where(
		ant.InSub(&tournamentCols.ID, ant.SubOf(seated, &tournamentPlayerCols.TournamentID)),
		ant.IsNull(&tournamentCols.AbortedAt), ant.IsNull(&tournamentCols.CompletedAt),
	).OrderByDesc(&tournamentCols.ID))
}

// ListInvitedTournaments returns the tournaments a player was invited to and hasn't
// answered yet, newest first.
func (store *Store) ListInvitedTournaments(ctx context.Context, playerID int64) ([]tournament.Tournament, error) {
	db := databaseOf(store)
	pending := db.TournamentPlayers.Where(ant.Eq(&tournamentPlayerCols.PlayerID, playerID),
		ant.Eq(&tournamentPlayerCols.Status, game.InvitationPending))
	return db.scanTournaments(ctx, db.Tournaments.
		Where(ant.InSub(&tournamentCols.ID, ant.SubOf(pending, &tournamentPlayerCols.TournamentID))).OrderByDesc(&tournamentCols.ID))
}

// AcceptTournamentInvitation accepts the invitation of a player, who throws on the board
// if one is given.
func (store *Store) AcceptTournamentInvitation(ctx context.Context, tournamentID, playerID int64, boardID *int64) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		n, err := tx.TournamentPlayers.
			Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID),
				ant.Eq(&tournamentPlayerCols.PlayerID, playerID),
				ant.Eq(&tournamentPlayerCols.Status, game.InvitationPending)).
			Update(ctx, ant.Set(&tournamentPlayerCols.Status, game.InvitationAccepted), ant.Set(&tournamentPlayerCols.BoardID, boardID))
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		return markBoardUsed(ctx, tx, boardID, time.Now())
	})
}

// RemoveTournamentParticipant removes a player from a tournament that hasn't started
// (declined, withdrawn or left in the lobby). A tournament that nobody accepted is deleted
// with its invitations, like a game (RemoveParticipant).
func (store *Store) RemoveTournamentParticipant(ctx context.Context, tournamentID, playerID int64) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		n, err := tx.TournamentPlayers.
			Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID),
				ant.Eq(&tournamentPlayerCols.PlayerID, playerID)).Delete(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrNotFound
		}
		accepted, err := tx.TournamentPlayers.Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID),
			ant.Eq(&tournamentPlayerCols.Status, game.InvitationAccepted)).Count(ctx)
		if err != nil || accepted > 0 {
			return err
		}
		if _, err := tx.TournamentPlayers.
			Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID)).Delete(ctx); err != nil {
			return err
		}
		t, err := tx.Tournaments.Find(ctx, tournamentID)
		if err != nil {
			return err
		}
		if _, err = tx.Tournaments.Where(ant.Eq(&tournamentCols.ID, tournamentID)).Delete(ctx); err != nil {
			return err
		}
		return deleteSettings(ctx, tx, t.Settings)
	})
}

// CompleteTournament stores when a tournament was completed, unless that is stored already.
func (store *Store) CompleteTournament(ctx context.Context, t *tournament.Tournament) error {
	_, err := databaseOf(store).Tournaments.
		Where(ant.Eq(&tournamentCols.ID, t.ID),
			ant.IsNull(&tournamentCols.CompletedAt)).
		Update(ctx, ant.Set(&tournamentCols.CompletedAt, t.CompletedAt))
	return err
}

// LeaveTournament stores that the players left the running tournament, those who didn't
// leave it before.
func (store *Store) LeaveTournament(ctx context.Context, tournamentID int64, playerIDs []int64, at time.Time) error {
	_, err := databaseOf(store).TournamentPlayers.
		Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID), ant.In(&tournamentPlayerCols.PlayerID, playerIDs...),
			ant.IsNull(&tournamentPlayerCols.LeftAt)).
		Update(ctx, ant.Set(&tournamentPlayerCols.LeftAt, &at))
	return err
}

// AbortTournament marks a tournament as aborted.
func (store *Store) AbortTournament(ctx context.Context, t *tournament.Tournament) error {
	_, err := databaseOf(store).Tournaments.
		Where(ant.Eq(&tournamentCols.ID, t.ID)).
		Update(ctx, ant.Set(&tournamentCols.AbortedAt, t.AbortedAt))
	return err
}

// ListTournamentGames returns the games of a tournament, oldest first.
func (store *Store) ListTournamentGames(ctx context.Context, tournamentID int64) ([]game.Game, error) {
	db := databaseOf(store)
	return db.scanGames(ctx, db.Games.Where(ant.Eq(&gameCols.TournamentID, &tournamentID)).OrderBy(&gameCols.ID))
}

// AddTournamentParticipant adds a player to a tournament in the lobby, invited or accepted
// (p.Status), as the last so far, on the board if one is given.
func (store *Store) AddTournamentParticipant(ctx context.Context, tournamentID int64, p tournament.Participant) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		last, err := one(ant.Raw[int](tx, "SELECT COALESCE(MAX(place), -1) FROM tournament_players WHERE tournament_id = ?", tournamentID).First(ctx))
		if err != nil {
			return err
		}
		p.TournamentID, p.Position = tournamentID, last+1
		if err := tx.TournamentPlayers.Insert(ctx, (*tournamentPlayerRow)(&p)); err != nil {
			return err
		}
		return markBoardUsed(ctx, tx, p.BoardID, time.Now())
	})
}

// StartTournament stores when the tournament started and the order of its players as
// drawn (t.Participants), the seeds of the bracket.
func (store *Store) StartTournament(ctx context.Context, t *tournament.Tournament) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.Tournaments.
			Where(ant.Eq(&tournamentCols.ID, t.ID)).
			Update(ctx, ant.Set(&tournamentCols.StartedAt, t.StartedAt)); err != nil {
			return err
		}
		for i := range t.Participants {
			t.Participants[i].Position = i
			if _, err := tx.TournamentPlayers.Where(ant.Eq(&tournamentPlayerCols.TournamentID, t.ID),
				ant.Eq(&tournamentPlayerCols.PlayerID, t.Participants[i].PlayerID)).
				Update(ctx, ant.Set(&tournamentPlayerCols.Position, i)); err != nil {
				return err
			}
		}
		return nil
	})
}

// SetTournamentParticipantBoard puts a player of a tournament on a board, or takes them off
// one with a nil board, like SetParticipantBoard.
func (store *Store) SetTournamentParticipantBoard(ctx context.Context, tournamentID, playerID int64, boardID *int64, at time.Time) error {
	return databaseOf(store).Tx(ctx, func(tx *database) error {
		if _, err := tx.TournamentPlayers.
			Where(ant.Eq(&tournamentPlayerCols.TournamentID, tournamentID),
				ant.Eq(&tournamentPlayerCols.PlayerID, playerID)).
			Update(ctx, ant.Set(&tournamentPlayerCols.BoardID, boardID)); err != nil {
			return err
		}
		return markBoardUsed(ctx, tx, boardID, at)
	})
}

// ListOpenTournaments returns the tournaments open for strangers with a free seat, newest
// first.
func (store *Store) ListOpenTournaments(ctx context.Context) ([]tournament.Tournament, error) {
	db := databaseOf(store)
	f := tournamentCols
	return db.scanTournaments(ctx, db.Tournaments.Where(ant.Gt(&f.Seats, 0), ant.IsNull(&f.AbortedAt),
		ant.SQLCond("? > (SELECT COUNT(*) FROM tournament_players WHERE tournament_id = ?)", ant.Col(&f.Seats), ant.Col(&f.ID)),
	).OrderByDesc(&f.ID))
}
