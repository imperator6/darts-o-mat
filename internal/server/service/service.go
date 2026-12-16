// Package service contains the use cases shared by the JSON API and the web frontend.
// All game operations are done on behalf of a logged-in account and check its permissions.
package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/notify"
	"github.com/sj14/darts-o-mat/internal/server/captcha"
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
