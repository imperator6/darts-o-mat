package game

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
)

// MaxLegs is the most legs a game (or a set) can need to win, MaxSets the most sets.
const (
	MaxLegs = 11
	MaxSets = 7
)

// The shortest and the longest time limit for a turn, in seconds.
const (
	MinTurnSeconds = 10
	MaxTurnSeconds = 600
)

// The fewest and the most rounds a leg may last (Settings.RoundLimit); the most is also
// the default.
const (
	MinRoundLimit = 5
	MaxRoundLimit = turn.RoundLimit
)

// MaxSkips is how many turns in a row a player may skip before they leave the game.
const MaxSkips = 3

type Mode string

const (
	ModeX01             Mode = "x01"
	ModeAroundTheClock  Mode = "around_the_clock"
	ModeCricket         Mode = "cricket"
	ModeFreeThrow       Mode = "free_throw"
	ModeSegmentTraining Mode = "segment_training"
)

// ErrNoWinner means the settings don't fit a mode without a winner (Mode.NoWinner): it can't
// be open for strangers, played in legs or sets, with a bull-off, or as a tournament.
var ErrNoWinner = errors.New("a game without a winner can't be open for strangers, played in legs or sets, with a bull-off or as a tournament")

// Discipline names the settings of a mode whose figures can't be compared with those of
// its usual games (StandardDiscipline), e.g. the marks per round of a cricket with more
// numbers: the statistics and the form count each discipline of a mode for itself. The
// mode decides which of its settings make another discipline (DisciplineOf); a discipline's
// name is only unique within its mode.
type Discipline string

// StandardDiscipline is the discipline of a mode's usual games.
const StandardDiscipline Discipline = ""

// CricketFromTen is the discipline of Cricket with the numbers 10 to 20 ("Tactics").
const CricketFromTen Discipline = "10-20"

const (
	TrainingDoubles  Discipline = "doubles"
	TrainingTriples  Discipline = "triples"
	TrainingSequence Discipline = "sequence"
)

// Settings are how a game is played: the mode with its settings, legs, sets, bulling
// off. A tournament has them once for all its games. Both store them as
// columns of their own table, except the mode's settings (a table per mode).
type Settings struct {
	Mode Mode `json:"mode"`
	// Legs is how many legs win the game, or a set when playing sets; at least 1.
	Legs int `ant:"default=1" json:"legs"`
	// Sets is how many sets win the game; 1 is a game without sets.
	Sets int `ant:"default=1" json:"sets"`
	// BullOff lets the players bull off for who starts the first leg.
	BullOff bool `ant:"default=false" json:"bull_off"`
	// TurnSeconds is how long a player has for their turn; if they take longer, the turn is
	// skipped, and after MaxSkips skipped turns in a row they leave the game. 0 is no limit.
	TurnSeconds int `ant:"default=0" json:"turn_seconds,omitempty"`
	// RoundLimit is how many rounds a leg lasts at most: then the player ahead wins it, see
	// package turn (a game without a winner is over). Without one it is MaxRoundLimit.
	RoundLimit int `ant:"default=100" json:"round_limit,omitempty"`
	// SettingsID is the row of the mode's settings in the mode's own table, set by the
	// store (the games of a tournament share the row of the tournament).
	SettingsID int64 `ant:"default=0" json:"-"`
	// Discipline is DisciplineOf the rules, set by the store when it saves them, so that SQL
	// can narrow the darts of a heatmap down to it.
	Discipline Discipline `ant:"default=''" json:"-"`
	// Rules are the settings of the mode, a pointer to the type that fits Mode (see
	// NewRules). To decode JSON, set Rules to NewRules(mode) first: json fills in what the
	// interface points to.
	Rules Rules `ant:"-" json:"rules"`
}

// WithDefaults fills in what wasn't given: a single leg, no sets and the highest round
// limit.
func (s Settings) WithDefaults() Settings {
	if s.Legs == 0 {
		s.Legs = 1
	}
	if s.Sets == 0 {
		s.Sets = 1
	}
	if s.RoundLimit == 0 {
		s.RoundLimit = MaxRoundLimit
	}
	return s
}

func (s Settings) Validate() error {
	if s.Legs < 1 || s.Legs > MaxLegs {
		return fmt.Errorf("legs must be between 1 and %d", MaxLegs)
	}
	if s.Sets < 1 || s.Sets > MaxSets {
		return fmt.Errorf("sets must be between 1 and %d", MaxSets)
	}
	if s.Mode.NoWinner() && (s.Legs != 1 || s.Sets != 1 || s.BullOff) {
		return ErrNoWinner
	}
	if s.RoundLimit < MinRoundLimit || s.RoundLimit > MaxRoundLimit {
		return fmt.Errorf("the round limit must be between %d and %d", MinRoundLimit, MaxRoundLimit)
	}
	if s.TurnSeconds != 0 && (s.TurnSeconds < MinTurnSeconds || s.TurnSeconds > MaxTurnSeconds) {
		return fmt.Errorf("the time for a turn must be between %d and %d seconds, or 0 for no limit", MinTurnSeconds, MaxTurnSeconds)
	}
	return s.validateRules()
}

// MaxSeats is the most players of a game that is open for strangers.
const MaxSeats = 8

// Lobby makes a game or tournament open for players without an invitation: Seats is the
// number of players it wants in total, the creator's and invited ones included; 0 means
// it isn't open. It starts once all seats are taken and the invited players accepted.
// Strangers see it in the list of open games until then, see service.OpenLobbies.
type Lobby struct {
	Seats int `ant:"default=0" json:"seats,omitempty"`
	// BoardOnly lets only players with a board take part, everyone: the creator, invited
	// friends and strangers. Their darts then come from cameras, not typed in by hand.
	BoardOnly bool `ant:"default=false" json:"board_only,omitempty"`
}

// Open reports whether strangers can join.
func (l Lobby) Open() bool {
	return l.Seats > 0
}

// Full reports whether no seat is free with that many players; a game that isn't open
// always is.
func (l Lobby) Full(players int) bool {
	return !l.Open() || players >= l.Seats
}

// CanStart reports whether a game or tournament with participants that answered so may
// start: someone is in, no invitation is pending and no seat is free.
func (l Lobby) CanStart(statuses []InvitationStatus) bool {
	return len(statuses) > 0 && l.Full(len(statuses)) && !slices.Contains(statuses, InvitationPending)
}

// ErrOpenWithoutTurnLimit means a game or tournament open for strangers has no time per
// turn: it needs one, so that a player who went away is skipped and then taken out
// (MaxSkips) instead of holding up the others.
var ErrOpenWithoutTurnLimit = errors.New("a game open for strangers needs a time per turn")

// Validate checks the lobby of a game or tournament with the settings s, which has players
// players so far and may have min to max in total.
func (l Lobby) Validate(s Settings, players, min, max int) error {
	switch {
	case l.Seats < 0:
		return errors.New("seats must not be negative")
	case l.BoardOnly && !l.Open():
		return errors.New("only players with a board can be asked for in a game open for strangers")
	case l.Open() && s.Mode.NoWinner():
		return ErrNoWinner
	case !l.Open():
		return nil
	case l.Seats < min || l.Seats > max:
		return fmt.Errorf("a game open for strangers needs %d to %d players", min, max)
	case players >= l.Seats:
		return errors.New("a game open for strangers needs a free seat")
	case s.TurnSeconds == 0:
		return ErrOpenWithoutTurnLimit
	}
	return nil
}

// Participant is a player of a game: its place in the throwing order, whether the player
// accepted the invitation (the players of the account that creates a game always have),
// and the board they throw on. All players of a game are equal; whoever controls a player
// (their account, or for a guest the account they are a guest of) enters their darts.
type Participant struct {
	GameID   int64 `json:"-"`
	PlayerID int64 `json:"player_id"`
	// Position is the place in the throwing order, counting up from 0 (not necessarily
	// without gaps after a player left the lobby).
	Position int              `ant:"column=place" json:"position"`
	Status   InvitationStatus `json:"status"`
	// BoardID is the board the player throws on: its cameras report their darts. Nil: they
	// enter their darts by hand.
	BoardID *int64 `json:"board_id,omitempty"`
	// BotSpreadUM is how far a bot's darts land from where it aims, in µm (the standard
	// deviation per direction); 0 for a player who isn't a bot. It belongs to the seat, so
	// a bot plays each game at the strength chosen for it.
	BotSpreadUM int       `ant:"default=0" json:"bot_spread_um,omitempty"`
	CreatedAt   time.Time `ant:"default=current_timestamp" json:"-"`
}

// Game holds what is needed to replay a game: its settings and the players in throwing
// order. The darts are stored separately and the current state is computed with Play.
type Game struct {
	ID int64 `json:"id"`
	Settings
	Lobby
	// Participants are the players in throwing order (see PlayerIDs). They are stored in a
	// table of their own and filled in when the game is loaded.
	Participants []Participant `ant:"-" json:"participants"`
	// BullOffCloser is the player the players found closer when bulling off ended in a
	// tie, see turn.Log.BullOffCloser.
	BullOffCloser *int64    `json:"bull_off_closer,omitempty"`
	CreatedAt     time.Time `ant:"default=current_timestamp" json:"created_at"`
	// StartedAt is when the game started: a player started it in the lobby, or the last
	// seat of an open game was taken. The first turn's time begins then. Nil while it waits
	// in the lobby.
	StartedAt *time.Time `json:"started_at,omitempty"`
	// CompletedAt is when a player of the finished game went on to another game or
	// tournament; after that it can't be undone or corrected anymore. Nil until then; see
	// Completed for the other way a game gets completed.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// AbortedAt is set when the game ended without a winner, because too many players left
	// it: it takes no more darts.
	AbortedAt *time.Time `json:"aborted_at,omitempty"`
	// TournamentID is the tournament the game is a match of (TournamentMatch, the index
	// in its schedule), nil for a single game.
	TournamentID    *int64 `json:"tournament_id,omitempty"`
	TournamentMatch int    `ant:"default=0" json:"tournament_match,omitempty"`
	// RematchOf is the finished game this one is the rematch of (service.Rematch), nil for
	// any other game. A game has at most one rematch.
	RematchOf *int64 `json:"rematch_of,omitempty"`
}

// PlayerIDs returns the players in throwing order.
func (g Game) PlayerIDs() []int64 {
	ids := make([]int64, len(g.Participants))
	for i, p := range g.Participants {
		ids[i] = p.PlayerID
	}
	return ids
}

// Participant returns the participant with the player ID.
func (g Game) Participant(playerID int64) (Participant, bool) {
	for _, p := range g.Participants {
		if p.PlayerID == playerID {
			return p, true
		}
	}
	return Participant{}, false
}

// Started reports whether the game left the lobby: darts can be thrown.
func (g Game) Started() bool {
	return g.StartedAt != nil
}

// CanStart reports whether the game in the lobby may start: no invitation is pending and
// no seat is free.
func (g Game) CanStart() bool {
	return !g.Started() && g.Lobby.CanStart(g.Statuses())
}

// Statuses returns the answers of the participants to their invitations.
func (g Game) Statuses() []InvitationStatus {
	statuses := make([]InvitationStatus, len(g.Participants))
	for i, p := range g.Participants {
		statuses[i] = p.Status
	}
	return statuses
}

// CompleteAfter is how long a finished game may stay as it is before it counts as
// completed by itself.
const CompleteAfter = time.Minute

// Completed reports whether the result of the game is final at the time: it was
// completed by a player going on (CompletedAt), or it is over and nothing happened for CompleteAfter. Until
// then the players can still correct it, e.g. a misdetected last dart. Nothing is stored
// for the second case and no timer runs: it is worked out whenever the game is looked at.
func (g Game) Completed(entries []throw.Dart, c turn.State, now time.Time) bool {
	if g.CompletedAt != nil {
		return true
	}
	return c.GameOver && len(entries) > 0 && now.Sub(entries[len(entries)-1].CreatedAt) >= CompleteAfter
}

// Aborted reports whether the game was aborted.
func (g Game) Aborted() bool {
	return g.AbortedAt != nil
}

func (g Game) Validate() error {
	if len(g.Participants) == 0 {
		return errors.New("a game needs at least one player")
	}
	if err := CheckPlayers(g.PlayerIDs()); err != nil {
		return err
	}
	if err := g.Lobby.Validate(g.Settings, len(g.Participants), 2, MaxSeats); err != nil {
		return err
	}
	return g.Settings.Validate()
}

// CheckPlayers checks that no player is listed twice, e.g. in a game or a tournament.
func CheckPlayers(playerIDs []int64) error {
	seen := map[int64]bool{}
	for _, id := range playerIDs {
		if seen[id] {
			return fmt.Errorf("player %d is listed twice", id)
		}
		seen[id] = true
	}
	return nil
}

// TurnDeadline returns when the turn of the player who is up ends (see
// Settings.TurnSeconds), for the log entries and the state they lead to: the turn began
// with the entry before its darts, the first turn with the start of the game. While the
// turn waits for the takeout the time counts from its last dart: then the darts are taken
// out by the server, so nobody who went away holds the game up. A bull-off dart has its
// time too. There is none without a limit, before the game started and after the game is
// over.
func (g Game) TurnDeadline(entries []throw.Dart, c turn.State) (time.Time, bool) {
	if g.TurnSeconds == 0 || c.GameOver {
		return time.Time{}, false
	}
	began := time.Time{}
	if c.WaitingForTakeout {
		began = entries[len(entries)-1].CreatedAt
	} else if i := len(entries) - c.DartsInTurn - 1; i >= 0 {
		began = entries[i].CreatedAt
	} else if g.StartedAt != nil {
		began = *g.StartedAt
	} else {
		return time.Time{}, false
	}
	return began.Add(time.Duration(g.TurnSeconds) * time.Second), true
}

// HasBots reports whether a bot plays in the game.
func (g Game) HasBots() bool {
	return slices.ContainsFunc(g.Participants, func(p Participant) bool { return p.BotSpreadUM > 0 })
}

// IsBot reports whether the player is a bot of the game: the server throws for them.
func (g Game) IsBot(playerID int64) bool {
	p, ok := g.Participant(playerID)
	return ok && p.BotSpreadUM > 0
}

// Aim returns the field the player who is up aims at with their next dart, in the state
// Play returned: the bull while bulling off, else what the mode's Aim says. False once the
// game is over.
func (g Game) Aim(st State) (throw.Dart, bool) {
	c := st.Common()
	if c.CurrentPlayerID == nil {
		return throw.Dart{}, false
	}
	if c.BullingOff {
		return throw.Dart{Number: dartboard.BullNumber, Segment: dartboard.Bullseye}, true
	}
	return modes[g.Mode].aim(g.Rules, st, *c.CurrentPlayerID), true
}

// WaitsForTakeout reports whether a finished turn waits until the darts were pulled out.
// Games with a board do: its cameras report the takeout, players without them confirm it.
func (g Game) WaitsForTakeout() bool {
	return slices.ContainsFunc(g.Participants, func(p Participant) bool { return p.BoardID != nil })
}

// State is a replayed game's state, of its mode's type: x01.State, aroundtheclock.State,
// cricket.State, segmenttraining.State or freethrow.State. The part all modes share is its turn.State.
type State interface {
	Common() turn.State
}

// Play replays the game's log (darts and takeouts, as stored) and returns its state.
func (g Game) Play(entries []throw.Dart) (State, error) {
	return g.play(entries, false, nil)
}

// PlayForStats also collects the attempt breakdown in target games.
func (g Game) PlayForStats(entries []throw.Dart) (State, error) {
	return g.play(entries, true, nil)
}

// PlayObserved uses the same rules as Play and optionally reports a small cursor
// after each entry. It does not replay prefixes or retain historical score states.
func (g Game) PlayObserved(entries []throw.Dart, observe func(turn.Step)) (State, error) {
	return g.play(entries, false, observe)
}

func (g Game) play(entries []throw.Dart, countTargetAttempts bool, observe func(turn.Step)) (State, error) {
	log := turn.Log{Entries: entries, PlayerIDs: g.PlayerIDs(), WaitForTakeout: g.WaitsForTakeout(), Legs: g.Legs, Sets: g.Sets, BullOff: g.BullOff, RoundLimit: g.RoundLimit, GameID: g.ID, CountTargetAttempts: countTargetAttempts, Observe: observe}
	if g.BullOffCloser != nil {
		if i := slices.Index(g.PlayerIDs(), *g.BullOffCloser); i >= 0 {
			log.BullOffCloser = &i
		}
	}
	def, ok := modes[g.Mode]
	if !ok {
		return nil, fmt.Errorf("unknown mode %q", g.Mode)
	}
	if err := g.validateRules(); err != nil {
		return nil, err
	}
	return def.play(g.Rules, g.PlayerIDs(), log)
}

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
)

// Score returns what each player has won in the game's state (see Play): sets in a
// game with sets, legs otherwise.
func (g Game) Score(state State) map[int64]int {
	score := map[int64]int{}
	for id, r := range state.Common().Records {
		score[id] = r.Legs
		if g.Sets > 1 {
			score[id] = r.Sets
		}
	}
	return score
}
