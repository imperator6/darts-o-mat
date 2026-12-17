package service

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/store"
)

// GameView is a game together with everything needed to show it to an account.
type GameView struct {
	Game    game.Game       `json:"game"`
	Players []player.Player `json:"players"` // in throwing order
	Darts   []throw.Dart    `json:"darts"`   // the log: darts, takeouts and players leaving
	State   game.State      `json:"state"`   // x01.State, segmenttraining.State, cricket.State or freethrow.State, depending on the mode
	// Completed is set once the result is final, see game.Game.Completed. Darts can't be
	// undone or corrected anymore then.
	Completed bool `json:"completed"`
	// Started is true once the game left the lobby: only then darts can be thrown.
	Started bool `json:"started"`
	// CanStart is true in the lobby once no invitation is pending and no seat is free
	// (game.Game.CanStart): a player may start it then.
	CanStart bool `json:"can_start"`
	// BoardNames are the names of the boards the players throw on, by player.
	BoardNames map[int64]string `json:"board_names,omitempty"`
	// CameraWarnings are the boards of the players that darts-o-cam reported warnings
	// about (board.Board.Warnings), each once.
	CameraWarnings []board.Board `json:"camera_warnings,omitempty"`
	// TurnDeadline is when the turn of the player who is up ends, nil without a limit
	// (game.Game.TurnDeadline). It is never earlier than the turn's time after a server
	// last started (Service.ServerStarted; one time for all replicas): the time it was down for a
	// restart or an update doesn't cost anyone a turn.
	TurnDeadline *time.Time `json:"turn_deadline,omitempty"`

	// The following fields depend on the account the view was created for.
	CanThrow bool `json:"can_throw"` // may enter and undo darts (once the game is ready, never after it was aborted)
	Invited  bool `json:"invited"`   // has a pending invitation to answer
	// HasLeft is set if the account's players left the game (LeaveGame); it can look at it
	// but not throw anymore.
	HasLeft bool `json:"has_left,omitempty"`
	// Mine are the players of the account the view was created for that take part: its
	// own player and its guests.
	Mine []int64 `json:"-"`
	// OwnPlayerID is the account's own player if it takes part in the game, else 0.
	OwnPlayerID int64 `json:"-"`
	// Ratings are the thumbs the account gave in this game, by rated player (true is up);
	// only once the game is over.
	Ratings map[int64]bool `json:"ratings,omitempty"`
	// Choices are who the viewer can add to the lobby or invite, only in the lobby.
	Choices *LobbyChoices `json:"choices,omitempty"`
	// BotSpreadUM is the spread in µm the lobby's form to add a bot starts at: the one the
	// viewer's bot last played the mode with, else bot.DefaultSpreadUM. Only in the lobby
	// of a game the viewer may add bots to (one that isn't open for strangers).
	BotSpreadUM int `json:"bot_spread_um,omitempty"`
	// Boards are the boards the viewer can pick: its own and those the other players of
	// the game throw on (friends at one board share it). Only for an invited player, to
	// accept on one, and for a viewer who can still throw, to change the board or take
	// their players off it (UseBoard).
	Boards []BoardChoice `json:"boards,omitempty"`
	// RematchID is the rematch of the finished game (Rematch) if the viewer takes part in
	// it, else 0. Only a view of one game looks it up (Service.Game, viewWithRematch), not
	// the views of a list.
	RematchID int64 `json:"rematch_id,omitempty"`
	// rematchKnown is set once the rematch was looked up; rematched once the game has a
	// rematch, with the viewer or without.
	rematchKnown, rematched bool
}

// MayEdit reports whether the viewer may correct the entry of the log at index i: it is a
// dart of one of their players who isn't a bot. A bot's darts are like another account's
// player's: taking one back would only let it throw again.
func (v GameView) MayEdit(i int) bool {
	return !v.Completed && i >= 0 && i < len(v.Darts) && v.Darts[i].IsDart() && v.IsMine(v.Darts[i].PlayerID) && !v.Game.IsBot(v.Darts[i].PlayerID)
}

// MayUndo reports whether the viewer may take back the last entry of the log: the last
// dart, or the takeout after it, is one of their players'. A player leaving can't be
// taken back.
func (v GameView) MayUndo() bool {
	if v.Completed {
		return false
	}
	for i := len(v.Darts) - 1; i >= 0; i-- {
		if v.Darts[i].Leave || v.Darts[i].Skip {
			return false
		}
		if v.Darts[i].IsDart() {
			return v.MayEdit(i)
		}
	}
	return false
}

// IsMine reports whether the player is one of the viewer's.
func (v GameView) IsMine(playerID int64) bool {
	return slices.Contains(v.Mine, playerID)
}

// BoardOf returns the board a player throws on, nil if they enter their darts by hand.
func (v GameView) BoardOf(playerID int64) *int64 {
	if p, ok := v.Game.Participant(playerID); ok {
		return p.BoardID
	}
	return nil
}

// HasCamera reports whether a player throws on a board with cameras.
func (v GameView) HasCamera(playerID int64) bool {
	return v.BoardOf(playerID) != nil
}

// HasBoard reports whether any player of the game throws on a board.
func (v GameView) HasBoard() bool {
	return v.Game.WaitsForTakeout()
}

// PlaysOn reports whether the player who is up throws on the board.
func (v GameView) PlaysOn(boardID int64) bool {
	cur := v.Common().CurrentPlayerID
	if cur == nil {
		return false
	}
	b := v.BoardOf(*cur)
	return b != nil && *b == boardID
}

// OnlyMine reports whether all players of the game are the viewer's: a game of one account
// alone, with guests.
func (v GameView) OnlyMine() bool {
	return len(v.Mine) == len(v.Game.Participants)
}

// Finished reports whether nothing happens in the game anymore: it is over or was
// aborted. A game that isn't finished is running, or waiting in the lobby (Ready).
func (v GameView) Finished() bool {
	return v.Game.Aborted() || v.Common().GameOver
}

// Common returns the part of the game's state that is the same for all modes.
func (v GameView) Common() turn.State {
	if v.State == nil {
		return turn.State{}
	}
	return v.State.Common()
}

// Pending reports whether the player hasn't answered the invitation to the game yet.
func (v GameView) Pending(playerID int64) bool {
	p, ok := v.Game.Participant(playerID)
	return ok && p.Status == game.InvitationPending
}

func (s *Service) views(ctx context.Context, acc account.Account, games []game.Game) ([]GameView, error) {
	views := []GameView{}
	for _, g := range games {
		v, err := s.view(ctx, acc, g)
		if err != nil {
			return nil, err
		}
		views = append(views, v)
	}
	return views, nil
}

// build computes everything of a game's view that doesn't depend on who looks at it.
func (s *Service) build(ctx context.Context, g game.Game) (GameView, error) {
	v := GameView{Game: g}
	v.Started, v.CanStart = g.Started(), g.CanStart()

	var err error
	if v.Darts, err = s.store.ListDarts(ctx, g.ID); err != nil {
		return GameView{}, err
	}
	if v.State, err = g.Play(v.Darts); err != nil {
		return GameView{}, err
	}
	v.Completed = g.Completed(v.Darts, v.Common(), s.now())
	// Completed by the minute without a change: whoever looks at it first stores that, like
	// buildTournament, so later lookups leave it out in SQL.
	if v.Completed && g.CompletedAt == nil && !g.Aborted() {
		now := s.now()
		v.Game.CompletedAt = &now
		if err := s.store.CompleteGame(ctx, &v.Game); err != nil {
			return GameView{}, err
		}
	}
	if d, ok := g.TurnDeadline(v.Darts, v.Common()); ok {
		started, err := s.opts.ServerStart.Started(ctx)
		if err != nil {
			return GameView{}, err
		}
		if earliest := started.Add(time.Duration(g.TurnSeconds) * time.Second); d.Before(earliest) {
			d = earliest
		}
		v.TurnDeadline = &d
	}
	if v.Players, err = s.store.GetPlayers(ctx, g.PlayerIDs()); err != nil {
		return GameView{}, err
	}
	// Players on the same board share it: each board is looked up once, nil if it was deleted.
	boards := map[int64]*board.Board{}
	for _, p := range g.Participants {
		if p.BoardID == nil {
			continue
		}
		if v.BoardNames == nil {
			v.BoardNames = map[int64]string{}
		}
		b, looked := boards[*p.BoardID]
		if !looked {
			found, err := s.store.GetBoard(ctx, *p.BoardID)
			switch {
			case err == nil:
				b = &found
				if len(found.Warnings) > 0 {
					v.CameraWarnings = append(v.CameraWarnings, found)
				}
			case !errors.Is(err, store.ErrNotFound):
				return GameView{}, err
			}
			boards[*p.BoardID] = b
		}
		if b != nil {
			v.BoardNames[p.PlayerID] = b.Name
		}
	}
	return v, nil
}

// participation is how an account takes part in a game or tournament: through the
// players it controls (account.Account.Controls).
type participation struct {
	mine    []int64 // the account's players that take part
	invited bool    // its own player hasn't answered the invitation yet
	canPlay bool    // one of its players accepted: it may throw, or start matches
}

// participationOf works out how the account takes part, from the players of a game or
// tournament and whose invitation is pending; ErrNotFound if it takes no part, so the
// game's existence isn't revealed. Nothing can be done in one that was aborted.
func participationOf(acc account.Account, players []player.Player, pending func(playerID int64) bool, aborted bool) (participation, error) {
	var pt participation
	accepted := false
	for _, p := range players {
		if acc.Controls(p) {
			pt.mine = append(pt.mine, p.ID)
			accepted = accepted || !pending(p.ID)
		}
	}
	if len(pt.mine) == 0 {
		return participation{}, ErrNotFound
	}
	pt.invited = pending(acc.PlayerID) && !aborted
	pt.canPlay = accepted && !aborted
	return pt, nil
}

// view builds the view of a game for an account, ErrNotFound if the account takes no part
// in it: no player of the account (its own or a guest) is a participant.
func (s *Service) view(ctx context.Context, acc account.Account, g game.Game) (GameView, error) {
	v, err := s.build(ctx, g)
	if err != nil {
		return GameView{}, err
	}
	pt, err := participationOf(acc, v.Players, v.Pending, g.Aborted())
	if err != nil {
		return GameView{}, err
	}
	v.Mine, v.Invited, v.CanThrow = pt.mine, pt.invited, pt.canPlay
	if slices.Contains(v.Mine, acc.PlayerID) {
		v.OwnPlayerID = acc.PlayerID
	}
	// The account's bots don't keep it in the game: they only throw while one of its
	// players does.
	if !slices.ContainsFunc(v.Mine, func(id int64) bool { return !v.Common().Records[id].Left && !g.IsBot(id) }) {
		v.HasLeft, v.CanThrow = true, false
	}
	if v.Common().GameOver && v.OwnPlayerID != 0 {
		ratings, err := s.store.ListRatingsBy(ctx, g.ID, v.OwnPlayerID)
		if err != nil {
			return GameView{}, err
		}
		for _, r := range ratings {
			if v.Ratings == nil {
				v.Ratings = map[int64]bool{}
			}
			v.Ratings[r.RatedID] = r.Up
		}
	}
	if v.Invited || (v.CanThrow && !v.Common().GameOver) {
		if v.Boards, err = s.boardChoices(ctx, acc, g); err != nil {
			return GameView{}, err
		}
	}
	if v.CanThrow && !v.Started {
		if v.Choices, err = s.lobbyChoices(ctx, acc, g.PlayerIDs()); err != nil {
			return GameView{}, err
		}
		if !g.Open() {
			if v.BotSpreadUM, err = s.lastBotSpread(ctx, acc, g.Mode); err != nil {
				return GameView{}, err
			}
		}
	}
	return v, nil
}

// viewWithRematch is view for one game shown on its own (Game, the answer to a change): it
// also looks up the rematch, a query the views of a list don't need.
func (s *Service) viewWithRematch(ctx context.Context, acc account.Account, g game.Game) (GameView, error) {
	v, err := s.view(ctx, acc, g)
	if err != nil {
		return GameView{}, err
	}
	if err := s.setRematch(ctx, &v); err != nil {
		return GameView{}, err
	}
	return v, nil
}
