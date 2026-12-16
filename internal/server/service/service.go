// Package service contains the use cases shared by the JSON API and the web frontend.
// All game operations are done on behalf of a logged-in account and check its permissions.
package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/common/notify"
	"github.com/sj14/darts-o-mat/internal/server/captcha"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/store"
	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrInvalid wraps errors caused by invalid input, e.g. unknown players or wrong settings.
	ErrInvalid = errors.New("invalid input")
	// ErrNotFound is also returned for games the account takes no part in, so their existence isn't revealed.
	ErrNotFound      = store.ErrNotFound
	ErrForbidden     = errors.New("not allowed")
	ErrNothingToUndo = errors.New("no dart to undo")
	ErrAborted       = errors.New("the game was aborted")
	// ErrCompleted means the result of the game is final, see game.Game.Completed.
	ErrCompleted = errors.New("the game is completed, its result can't be changed anymore")
	// ErrNotOver means the game isn't over yet, e.g. to rate its players.
	ErrNotOver = fmt.Errorf("%w: the game isn't over", ErrInvalid)
	// ErrChangesThrowers means a correction would change who threw later darts,
	// e.g. a bust that ends a turn early: the later darts have to be taken back instead.
	ErrChangesThrowers = fmt.Errorf("%w: the correction would change who threw the later darts", ErrInvalid)
	ErrInviteSelf      = fmt.Errorf("%w: you can't invite yourself", ErrInvalid)
	// ErrGuestNameTaken means the account already has a player (itself or a guest) with that name.
	ErrGuestNameTaken = fmt.Errorf("%w: a player with this name already exists", ErrInvalid)
)

// NotFriendError is returned when inviting an account that isn't a friend. It wraps ErrInvalid.
type NotFriendError struct {
	Username string
}

func (e NotFriendError) Error() string {
	return fmt.Sprintf("%v: %q is not your friend", ErrInvalid, e.Username)
}

func (e NotFriendError) Unwrap() error {
	return ErrInvalid
}

// UnknownUserError is returned when inviting a username that doesn't exist. It wraps ErrInvalid.
type UnknownUserError struct {
	Username string
}

func (e UnknownUserError) Error() string {
	return fmt.Sprintf("%v: unknown user %q", ErrInvalid, e.Username)
}

func (e UnknownUserError) Unwrap() error {
	return ErrInvalid
}

type Options struct {
	// MaxLoginFailures is how many failed logins a username may have within 15 minutes
	// before logging in as it is refused (ErrTooManyLogins) until they are older; 0 is no
	// limit.
	MaxLoginFailures int
	// ClientIPHeader names the header in which a proxy in front of the server passes the
	// address of the client, e.g. X-Forwarded-For; empty uses the address of the connection.
	// Only set it if all requests come through that proxy, anyone can send the header
	// otherwise. See Service.ClientNetwork.
	ClientIPHeader string
	// Captcha checks that registrations come from a person; nil checks nothing.
	Captcha captcha.Verifier
	// Bus carries the live updates to the other replicas of the server; nil keeps them in
	// the process (one replica).
	Bus Bus
	// Lock, LoginFailures, LastSeen and ServerStart keep what the replicas share besides
	// the live updates (see replicas.go); nil uses the database.
	Lock          Locker
	LoginFailures LoginFailures
	LastSeen      LastSeen
	ServerStart   ServerStart
	// PasswordCost is the bcrypt cost of the password hashes, 0 for bcrypt.DefaultCost.
	// Only tests set it: a hash takes about 85 ms at the default, and they register and
	// log in a lot.
	PasswordCost int
}

type Service struct {
	store *store.Store
	opts  Options
	// mu serializes changes to the darts and players of games in this process, so two
	// darts can't both pass the replay check against the same previous state; see lock.
	mu sync.Mutex
	// games notifies about changed games, by ID.
	games notify.Hub[int64]
	// tournaments notifies about changed tournaments, by ID: their own changes and those
	// of their games.
	tournaments notify.Hub[int64]
	// logins limits the failed logins per username, nil without a limit.
	logins   *loginLimiter
	networks *loginLimiter
	// watchEvery is how often a live stream notes that its account is online (seenEvery,
	// shorter in tests).
	watchEvery time.Duration
	// timers end the turn of a game with a time limit, by game ID (see watchTurn); retries
	// counts the failed tries since the game last changed (retryTurn).
	timers   map[int64]*time.Timer
	retries  map[int64]int
	timersMu sync.Mutex
	// now is the time, replaced in tests.
	now func() time.Time
	// shuffle draws the order of the players when a game or tournament starts, like
	// rand.Shuffle; replaced in tests.
	shuffle func(n int, swap func(i, j int))
	// bots is where the bots' darts land (bot.Throw), only used under the lock; botPause is
	// how long a bot waits before each dart and before pulling its darts out, so the others
	// can follow (shorter in tests). See botturn.go.
	bots     *rand.Rand
	botPause time.Duration
	// dummyHash is compared against when a username doesn't exist, so a failed login takes
	// the same time whether the username exists or not.
	dummyHash []byte
}

func New(store *store.Store, opts Options) *Service {
	s := &Service{store: store, opts: opts, timers: map[int64]*time.Timer{}, retries: map[int64]int{}, watchEvery: seenEvery, now: time.Now, shuffle: rand.Shuffle,
		bots: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), botPause: botPause}
	if s.opts.Lock == nil {
		s.opts.Lock = store
	}
	if s.opts.LoginFailures == nil {
		s.opts.LoginFailures = store
	}
	if s.opts.LastSeen == nil {
		s.opts.LastSeen = store
	}
	if s.opts.ServerStart == nil {
		s.opts.ServerStart = store
	}
	if s.opts.PasswordCost == 0 {
		s.opts.PasswordCost = bcrypt.DefaultCost
	}
	s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("darts-o-mat"), s.opts.PasswordCost)
	s.limitLogins(opts.MaxLoginFailures)
	return s
}

// GameView is a game together with everything needed to show it to an account.
type GameView struct {
	Game    game.Game       `json:"game"`
	Players []player.Player `json:"players"` // in throwing order
	Darts   []throw.Dart    `json:"darts"`   // the log: darts, takeouts and players leaving
	State   game.State      `json:"state"`   // x01.State, aroundtheclock.State, cricket.State or freethrow.State, depending on the mode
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

// checkOwnPlayers checks that the players are the account's own player or its guests (its
// bots too; where a bot may sit is checkBotSeats').
func (s *Service) checkOwnPlayers(ctx context.Context, acc account.Account, playerIDs []int64) error {
	players, err := s.store.GetPlayers(ctx, playerIDs)
	if err != nil {
		return err
	}
	for _, id := range playerIDs {
		if !slices.ContainsFunc(players, func(p player.Player) bool { return p.ID == id && acc.Controls(p) }) {
			return fmt.Errorf("%w: player %d is neither you nor one of your guests", ErrInvalid, id)
		}
	}
	return nil
}

// invitedPlayers returns the players of the accounts to invite, by username. Only
// friends can be invited.
func (s *Service) invitedPlayers(ctx context.Context, acc account.Account, usernames []string) ([]int64, error) {
	var invited []int64
	for _, username := range usernames {
		username = account.NormalizeUsername(username)
		if username == "" {
			continue
		}
		other, err := s.store.GetAccountByUsername(ctx, username)
		if errors.Is(err, store.ErrNotFound) {
			return nil, UnknownUserError{Username: username}
		}
		if err != nil {
			return nil, err
		}
		if other.ID == acc.ID {
			return nil, ErrInviteSelf
		}
		friends, err := s.areFriends(ctx, acc.ID, other.ID)
		if err != nil {
			return nil, err
		}
		if !friends {
			return nil, NotFriendError{Username: username}
		}
		invited = append(invited, other.PlayerID)
	}
	return invited, nil
}

// Game returns the view of one game for the account, with its rematch: for the game's page
// and as the answer to a change.
func (s *Service) Game(ctx context.Context, acc account.Account, id int64) (GameView, error) {
	g, err := s.store.GetGame(ctx, id)
	if err != nil {
		return GameView{}, err
	}
	return s.viewWithRematch(ctx, acc, g)
}

// loadView is Game without the rematch, for the checks before a change under the lock,
// which don't need it.
func (s *Service) loadView(ctx context.Context, acc account.Account, id int64) (GameView, error) {
	g, err := s.store.GetGame(ctx, id)
	if err != nil {
		return GameView{}, err
	}
	return s.view(ctx, acc, g)
}

// ListGames returns the most recent games with a player of the account, newest first.
func (s *Service) ListGames(ctx context.Context, acc account.Account, limit int) ([]GameView, error) {
	games, err := s.store.ListGames(ctx, acc.ID, acc.PlayerID, limit)
	if err != nil {
		return nil, err
	}
	return s.views(ctx, acc, games)
}

// Invitations returns the games the account was invited to and hasn't answered yet.
func (s *Service) Invitations(ctx context.Context, acc account.Account) ([]GameView, error) {
	games, err := s.store.ListInvitedGames(ctx, acc.PlayerID)
	if err != nil {
		return nil, err
	}
	open := games[:0]
	for _, g := range games {
		if !g.Aborted() {
			open = append(open, g)
		}
	}
	return s.views(ctx, acc, open)
}

// abortGame marks the game as aborted and tells its subscribers. The caller holds the lock (s.lock).
func (s *Service) abortGame(ctx context.Context, g *game.Game) error {
	now := s.now()
	g.AbortedAt = &now
	if err := s.store.AbortGame(ctx, g); err != nil {
		return err
	}
	s.notifyGame(*g)
	return nil
}

// DecideBullOff settles a tie when bulling off: the players found playerID closer, so
// they start instead of throwing again. Without cameras the darts are only entered by
// field, e.g. both hit the bull.
func (s *Service) DecideBullOff(ctx context.Context, acc account.Account, gameID, playerID int64) (GameView, error) {
	return s.changeGame(ctx, "DecideBullOff", acc, gameID, func(g *game.Game, v GameView) error {
		if !slices.Contains(v.Common().BullOffTie, playerID) {
			return fmt.Errorf("%w: player %d isn't tied when bulling off", ErrInvalid, playerID)
		}
		g.BullOffCloser = &playerID
		return s.store.SetBullOffCloser(ctx, g)
	})
}

// AddDart registers the next dart of a game, for the player who is up, who has to be one
// of the account's and not a bot (ErrForbidden otherwise: nobody enters darts for another
// account's player, the cameras of a board do, see AddBoardDart; the server throws for a
// bot). The dart is only stored if the
// game accepts it; otherwise the error wraps dartboard.ErrInvalid or turn.ErrGameOver.
// A missing multiplier counts as single. Positions only come from the cameras
// (AddBoardDart), so a position given here is dropped.
func (s *Service) AddDart(ctx context.Context, acc account.Account, gameID int64, d throw.Dart) (GameView, error) {
	d.X, d.Y = nil, nil
	return s.changeGame(ctx, "AddDart", acc, gameID, func(g *game.Game, v GameView) error {
		if cur := v.Common().CurrentPlayerID; cur != nil && (!v.IsMine(*cur) || v.Game.IsBot(*cur)) {
			return ErrForbidden
		}
		if v.Common().WaitingForTakeout {
			return turn.ErrWaitingForTakeout // the replay would take the dart for the takeout
		}
		return s.storeDart(ctx, g, v, d)
	})
}

func (s *Service) storeDart(ctx context.Context, g *game.Game, v GameView, d throw.Dart) error {
	d.ID, d.GameID, d.CreatedAt = 0, g.ID, time.Time{} // the database sets the time
	normalizeDart(&d)
	if cur := v.Common().CurrentPlayerID; cur != nil {
		d.PlayerID = *cur // the replay below refuses the dart if the game is over
	}
	// The stored darts were accepted before, so an error can only come from the new
	// one, e.g. turn.ErrGameOver.
	if _, err := g.Play(append(v.Darts, d)); err != nil {
		return err
	}
	return s.store.AddDart(ctx, &d)
}

// UndoDart removes the last entry of the game's log, if the last dart is one of the
// account's players' (ErrForbidden otherwise). It may be a takeout: then the player
// waits for it again.
func (s *Service) UndoDart(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	return s.changeGame(ctx, "UndoDart", acc, gameID, func(g *game.Game, v GameView) error {
		if v.Completed {
			return ErrCompleted
		}
		if !v.MayUndo() {
			if len(v.Darts) == 0 {
				return ErrNothingToUndo
			}
			return ErrForbidden
		}
		err := s.store.DeleteLastDart(ctx, g.ID)
		if errors.Is(err, store.ErrNotFound) {
			return ErrNothingToUndo
		}
		return err
	})
}

// EditDart corrects what an earlier dart hit, e.g. when the cameras or a player got it
// wrong. Only the account of the player who threw it may (ErrForbidden otherwise). The
// whole game is replayed with the correction. It is refused if the game doesn't add up
// anymore (the replay's error), or if the correction ends a turn at a different dart,
// so that later darts would count for another player (ErrChangesThrowers).
func (s *Service) EditDart(ctx context.Context, acc account.Account, gameID, dartID int64, d throw.Dart) (GameView, error) {
	return s.changeGame(ctx, "EditDart", acc, gameID, func(g *game.Game, v GameView) error {
		if v.Completed {
			return ErrCompleted
		}
		darts := slices.Clone(v.Darts)
		i := slices.IndexFunc(darts, func(e throw.Dart) bool { return e.ID == dartID && e.IsDart() })
		if i < 0 {
			return ErrNotFound
		}
		if !v.MayEdit(i) {
			return ErrForbidden
		}
		normalizeDart(&d)
		d.ID, d.GameID, d.PlayerID = dartID, g.ID, darts[i].PlayerID
		darts[i] = d
		if _, err := g.Play(darts); errors.Is(err, turn.ErrWrongThrower) {
			return ErrChangesThrowers
		} else if err != nil {
			return err
		}
		return s.store.UpdateDart(ctx, &d)
	})
}

// normalizeDart completes a dart: a dart without a segment counts as a single (side
// unknown). Takeouts go through Takeout.
func normalizeDart(d *throw.Dart) {
	d.Takeout, d.Leave, d.Skip = false, false, false
	if d.Segment == dartboard.NoSegment {
		d.Segment = dartboard.Single
	}
}

// Takeout records that the darts were pulled out, so the next player throws. It only
// matters for games with a board (see game.Game.WaitsForTakeout) and only after darts
// were thrown in the current turn; otherwise nothing happens.
func (s *Service) Takeout(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	return s.changeGame(ctx, "Takeout", acc, gameID, func(g *game.Game, v GameView) error {
		return s.storeTakeout(ctx, g, v)
	})
}

func (s *Service) storeTakeout(ctx context.Context, g *game.Game, v GameView) error {
	if c := v.Common(); c.GameOver || (!c.WaitingForTakeout && c.DartsInTurn == 0) {
		return nil
	}
	return s.store.AddDart(ctx, &throw.Dart{GameID: g.ID, Takeout: true})
}

// changeGame applies change to a game the account may throw in and tells the game's
// subscribers. Changes are applied one at a time, so change sees the current darts in
// v and two darts can't both pass the replay check against the same state. The name
// of the operation goes into the log when it holds the lock long.
func (s *Service) changeGame(ctx context.Context, name string, acc account.Account, gameID int64, change func(g *game.Game, v GameView) error) (GameView, error) {
	g, err := s.changeLocked(ctx, name, func() (GameView, error) {
		return s.throwableGame(ctx, acc, gameID)
	}, change)
	if err != nil {
		return GameView{}, err
	}
	return s.viewWithRematch(ctx, acc, g)
}

// changeByCameras is changeGame for what a board's cameras report, in the running game
// on the board (ErrNoActiveGame without one), found under the lock. It isn't done by an
// account, so there are no rights to check and the view has nothing of a viewer. It
// returns the game's id: that is all darts-o-cam reads of the answer, so no view is built
// for it.
func (s *Service) changeByCameras(ctx context.Context, name string, b board.Board, change func(g *game.Game, v GameView) error) (int64, error) {
	g, err := s.changeLocked(ctx, name, func() (GameView, error) {
		return s.activeGame(ctx, b)
	}, change)
	if err != nil {
		return 0, err
	}
	return g.ID, nil
}

// changeLocked loads the game's view, applies change to it and tells the game's
// subscribers, all under the lock. The caller builds its answer after the lock: it may
// then show a later change of someone else as well, which is only newer, and every
// change waits for the lock no longer than needed (with SQLite's one connection the
// views would wait for the pages that render the change at the same time).
func (s *Service) changeLocked(ctx context.Context, name string, load func() (GameView, error), change func(g *game.Game, v GameView) error) (game.Game, error) {
	unlock, err := s.lock(ctx, name)
	if err != nil {
		return game.Game{}, err
	}
	defer unlock()
	v, err := load()
	if err != nil {
		return game.Game{}, err
	}
	g := v.Game
	if err := change(&g, v); err != nil {
		return game.Game{}, err
	}
	s.notifyGame(g)
	return g, nil
}

// throwableGame returns the view of the game if the account may enter darts right now.
// The caller holds the lock (s.lock).
func (s *Service) throwableGame(ctx context.Context, acc account.Account, gameID int64) (GameView, error) {
	v, err := s.loadView(ctx, acc, gameID)
	if err != nil {
		return GameView{}, err
	}
	if v.Game.Aborted() {
		return GameView{}, ErrAborted
	}
	if !v.CanThrow {
		return GameView{}, ErrForbidden
	}
	if !v.Started {
		return GameView{}, ErrNotReady
	}
	return v, nil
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

// lock orders the changes of games and seats: in this process with mu, across the
// replicas with Options.Lock (the database's: an advisory lock on PostgreSQL), taken in
// this order so that only one request per replica waits for it. Call unlock when the
// change is done. name is the operation, logged when it holds the lock long.
func (s *Service) lock(ctx context.Context, name string) (unlock func(), err error) {
	s.mu.Lock()
	release, err := s.opts.Lock.Lock(ctx)
	if err != nil {
		s.mu.Unlock()
		return nil, fmt.Errorf("lock: %w", err)
	}
	locked := time.Now()
	return func() {
		release()
		s.mu.Unlock()
		if held := time.Since(locked); held > slowLock {
			log.Printf("%s held the lock for %v", name, held)
		}
	}, nil
}

// slowLock is how long the lock may be held before it is logged: all changes of games and
// seats wait for it, across all replicas.
const slowLock = 100 * time.Millisecond
