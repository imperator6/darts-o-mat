// Package stats sums up the statistics of a player over many games.
package stats

import (
	"math"
	"net/url"
	"slices"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
)

// Record is what all modes count: games, wins, won legs and sets, the best leg and
// tournaments.
type Record struct {
	Games   int `json:"games"`
	Wins    int `json:"wins"`
	Legs    int `json:"legs"`     // legs won
	Sets    int `json:"sets"`     // sets won
	BestLeg int `json:"best_leg"` // fewest darts in a won leg, 0 without one
	// Finished tournaments of the mode the player took part in, and won.
	Tournaments    int `json:"tournaments"`
	TournamentWins int `json:"tournament_wins"`
	// Running games and tournaments of the mode the player left themselves (Quit).
	GamesLeft       int `json:"games_left"`
	TournamentsLeft int `json:"tournaments_left"`
	// Averages of the games' and legs' durations (see turn.Times), zero without timed ones.
	AvgGame time.Duration `json:"avg_game"`
	AvgLeg  time.Duration `json:"avg_leg"`

	gameTime, legTime     time.Duration
	timedGames, timedLegs int
}

type X01 struct {
	Record
	Darts           int       `json:"darts"`
	Points          uint64    `json:"points"`
	Average         float64   `json:"average"` // points per three darts
	HighestTurn     uint64    `json:"highest_turn"`
	Turns           x01.Turns `json:"turns"` // per step of x01.TurnScores
	HighestCheckout uint64    `json:"highest_checkout"`
}

// TargetStats counts exact hits in segment training and numbers hit in around the clock.
type TargetStats struct {
	Record
	Darts   int     `json:"darts"`
	Hits    int     `json:"hits"`
	HitRate float64 `json:"hit_rate"`
}

type Cricket struct {
	Record
	Darts int     `json:"darts"`
	Marks int     `json:"marks"` // marks that counted, see cricket.Stats
	MPR   float64 `json:"mpr"`   // marks per round of three darts
}

type AroundTheClock = TargetStats
type SegmentTraining = TargetStats

// Summary of a player over all finished games.
type Summary struct {
	Player          player.Player      `json:"player"`
	X01             X01                `json:"x01"`
	AroundTheClock  AroundTheClock     `json:"around_the_clock"`
	Cricket         Cricket            `json:"cricket"`
	SegmentTraining SegmentTraining    `json:"segment_training"`
	TargetAttempts  targets.KindCounts `json:"target_attempts,omitempty"`
	// Heat is where the player's darts hit the board; empty without camera darts.
	Heat Heat `json:"heat"`
	// Reputation is the thumbs the player got from others after games.
	Reputation player.Reputation `json:"reputation"`
}

// Result is what one player got out of one game that is over: the building block of a
// Summary. It is stored (table game_stats) once the game is completed, because then
// nothing can change anymore; the statistics add up the results instead of replaying
// every game.
type Result struct {
	GameID   int64
	PlayerID int64
	Mode     game.Mode
	// Discipline is the game's, see game.Discipline.
	Discipline game.Discipline
	Won        bool
	// Bots is set when a bot played in the game: the statistics show the games against
	// bots apart from those against people (Opponents).
	Bots    bool
	Legs    int // legs won
	Sets    int // sets won
	BestLeg int // fewest darts in a won leg, 0 without one
	// GameTime is the duration of the game (0 without times), LegTime the sum of the
	// durations of its timed legs.
	GameTime  time.Duration
	LegTime   time.Duration
	TimedLegs int
	Darts     int
	// X01: points scored, the turns by their points and the highest finish.
	Points      uint64
	HighestTurn uint64
	Checkout    uint64
	// The turns per step of x01.TurnScores, a column each (see Turns). Games completed
	// before 60+ and 170+ were counted have 0 there and their 170 to 179 in Turns140.
	Turns60, Turns100, Turns140, Turns170, Turns180 int
	// Target games: darts that hit the target and counts by the type aimed at.
	// A nil TargetAttempts means a result needs to be backfilled.
	Hits           int
	TargetAttempts *targets.KindCounts `ant:"-"`
	// Cricket: marks that counted (see cricket.Stats).
	Marks int
}

// Opponents narrows the statistics down to the games against people, without a bot (the
// default), or to those against bots: winning against a bot says nothing about how one
// does against people.
type Opponents string

const (
	AgainstPeople Opponents = ""
	AgainstBots   Opponents = "bots"
)

// OpponentsOf reads the opponents of a query (?opponents=bots); anything else is people.
func OpponentsOf(s string) Opponents {
	if Opponents(s) == AgainstBots {
		return AgainstBots
	}
	return AgainstPeople
}

// Filter narrows the statistics down: the heatmap to the darts of one mode (Mode, empty
// for all), everything to one discipline (Discipline; the standard one of each mode when
// it shows all modes), and the games to those against people or those against bots
// (Opponents). Tournaments and the games left early are only among those against people,
// as bots play in neither.
type Filter struct {
	Mode       game.Mode
	Discipline game.Discipline
	Opponents  Opponents
}

// TargetTraining is a statistics view of both target modes, not a playable mode.
const TargetTraining game.Mode = "target_training"

func IsTargetMode(mode game.Mode) bool {
	return mode == game.ModeAroundTheClock || mode == game.ModeSegmentTraining
}

func (f Filter) ShowsTargetTraining() bool {
	return f.Mode == TargetTraining || IsTargetMode(f.Mode)
}

func (f Filter) CountsTargetAttempts(r Result) bool {
	return IsTargetMode(r.Mode) && r.Bots == (f.Opponents == AgainstBots) &&
		(f.Mode == TargetTraining || (f.Mode == r.Mode && f.Discipline == r.Discipline))
}

// FilterOf reads a filter from a query (?mode=cricket&discipline=…&opponents=bots): a mode
// or discipline that doesn't exist means all modes or the standard discipline.
func FilterOf(q url.Values) Filter {
	f := Filter{Mode: game.Mode(q.Get("mode")), Opponents: OpponentsOf(q.Get("opponents"))}
	if f.Mode == TargetTraining {
		return f
	}
	if game.NewRules(f.Mode) == nil {
		f.Mode = ""
		return f
	}
	discipline := game.Discipline(q.Get("discipline"))
	if slices.Contains(game.Disciplines(f.Mode), discipline) {
		f.Discipline = discipline
	}
	return f
}

// Counts reports whether the result is of a game the statistics are narrowed down to.
func (f Filter) Counts(r Result) bool {
	return f.Mode != TargetTraining && r.Discipline == f.Discipline && r.Bots == (f.Opponents == AgainstBots)
}

// CountsTournament reports whether the finished tournament counts in the statistics.
func (f Filter) CountsTournament(t TournamentResult) bool {
	return f.Mode != TargetTraining && t.Discipline == f.Discipline && f.Opponents == AgainstPeople
}

// CountsQuit reports whether the game or tournament left counts in the statistics.
func (f Filter) CountsQuit(q Quit) bool {
	return f.Mode != TargetTraining && q.Discipline == f.Discipline && f.Opponents == AgainstPeople
}

// ResultsOf returns the result of every player of a game that is over (see
// game.Game.Play), none for a game that isn't.
func ResultsOf(g game.Game, state game.State) []Result {
	c := state.Common()
	if !c.GameOver {
		return nil
	}
	var results []Result
	for id := range c.Records {
		if r, ok := resultOf(state, id); ok {
			r.GameID, r.Discipline, r.Bots = g.ID, g.Discipline, g.HasBots()
			results = append(results, r)
		}
	}
	return results
}

// resultOf is the result of one player, if the game is over and they took part.
func resultOf(state game.State, playerID int64) (Result, bool) {
	c := state.Common()
	rec, ok := c.Records[playerID]
	if !c.GameOver || !ok {
		return Result{}, false
	}
	r := Result{
		PlayerID: playerID,
		Won:      c.WinnerID != nil && *c.WinnerID == playerID, // a game without a winner has none
		Legs:     rec.Legs,
		Sets:     rec.Sets,
		BestLeg:  rec.BestLeg,
		GameTime: max(c.Times.Game.Duration(), 0),
	}
	for _, l := range c.Times.Legs {
		if d := l.Duration(); d > 0 {
			r.LegTime += d
			r.TimedLegs++
		}
	}
	switch st := state.(type) {
	case x01.State:
		p, _ := st.Player(playerID)
		r.Mode = game.ModeX01
		r.Darts, r.Points = p.Stats.Darts, p.Stats.Points
		r.HighestTurn, r.Checkout = p.Stats.HighestTurn, p.Stats.Checkout
		r.setTurns(p.Stats.Turns)
	case aroundtheclock.State:
		p, _ := st.Player(playerID)
		r.setTargetStats(game.ModeAroundTheClock, p.Stats)
	case segmenttraining.State:
		p, _ := st.Player(playerID)
		r.setTargetStats(game.ModeSegmentTraining, p.Stats)
	case cricket.State:
		p, _ := st.Player(playerID)
		r.Mode = game.ModeCricket
		r.Darts, r.Marks = p.Stats.Darts, p.Stats.Marks
	default:
		return Result{}, false
	}
	return r, true
}

func (r *Result) setTargetStats(mode game.Mode, s targets.Stats) {
	r.Mode = mode
	r.Darts, r.Hits = s.Darts, s.Hits
	if counts := s.CountsByKind(); counts != nil {
		r.TargetAttempts = &counts
	}
}

func (s *Summary) AddTargetAttempts(r Result) {
	if r.TargetAttempts == nil || len(*r.TargetAttempts) == 0 {
		return
	}
	if s.TargetAttempts == nil {
		s.TargetAttempts = make(targets.KindCounts)
	}
	s.TargetAttempts.Add(*r.TargetAttempts)
}

// Add adds a game with its state (see game.Game.Play) to the summary.
// Games that are not over or that the player didn't take part in are skipped.
func (s *Summary) Add(state game.State) {
	if r, ok := resultOf(state, s.Player.ID); ok {
		s.AddResult(r)
	}
}

// AddResult adds the result of one game of the player to the summary.
func (s *Summary) AddResult(r Result) {
	switch r.Mode {
	case game.ModeX01:
		s.X01.Record.add(r)
		s.X01.add(r)
	case game.ModeAroundTheClock:
		s.AroundTheClock.Record.add(r)
		s.AroundTheClock.add(r)
	case game.ModeCricket:
		s.Cricket.Record.add(r)
		s.Cricket.add(r)
	case game.ModeSegmentTraining:
		s.SegmentTraining.Record.add(r)
		s.SegmentTraining.add(r)
	}
}

func (r *Record) add(res Result) {
	r.Games++
	r.Legs += res.Legs
	r.Sets += res.Sets
	r.BestLeg = best(r.BestLeg, res.BestLeg)
	if res.Won {
		r.Wins++
	}
	if res.GameTime > 0 {
		r.gameTime += res.GameTime
		r.timedGames++
		r.AvgGame = r.gameTime / time.Duration(r.timedGames)
	}
	r.legTime += res.LegTime
	r.timedLegs += res.TimedLegs
	if r.timedLegs > 0 {
		r.AvgLeg = r.legTime / time.Duration(r.timedLegs)
	}
}

func (s *X01) add(p Result) {
	s.Darts += p.Darts
	s.Points += p.Points
	if s.Darts > 0 {
		s.Average = float64(s.Points) * 3 / float64(s.Darts)
	}
	s.HighestTurn = max(s.HighestTurn, p.HighestTurn)
	s.Turns.Add(p.Turns())
	s.HighestCheckout = max(s.HighestCheckout, p.Checkout)
}

func (s *TargetStats) add(p Result) {
	s.Darts += p.Darts
	s.Hits += p.Hits
	if s.Darts > 0 {
		s.HitRate = float64(s.Hits) / float64(s.Darts)
	}
}

func (s *Cricket) add(p Result) {
	s.Darts += p.Darts
	s.Marks += p.Marks
	s.MPR = cricket.MPR(s.Marks, s.Darts)
}

// FormGames is how many of a player's most recent completed games of a mode their form is
// worked out from, so it shows how they play now; MinFormGames is how many it needs.
const (
	FormGames    = 20
	MinFormGames = 3
)

// Form is how well a player plays a mode lately, to find opponents of about the same
// strength: the three-dart average in X01, the share of hits in around the clock and segment training, the
// marks per round in cricket. All hardly depend on the game's settings (start score,
// check-out, bull, multiplier skips, variant), unlike e.g. the darts to finish. results
// are the player's of the mode, the most recent FormGames of them; ok is false with fewer
// than MinFormGames.
func Form(mode game.Mode, results []Result) (form float64, ok bool) {
	if len(results) < MinFormGames {
		return 0, false
	}
	var s Summary
	for _, r := range results {
		s.AddResult(r)
	}
	switch mode {
	case game.ModeX01:
		return s.X01.Average, true
	case game.ModeAroundTheClock:
		return s.AroundTheClock.HitRate, true
	case game.ModeCricket:
		return s.Cricket.MPR, true
	case game.ModeSegmentTraining:
		return s.SegmentTraining.HitRate, true
	}
	return 0, false
}

// How far apart two forms may be (FormWait): FormStep of the mode at first, one more step
// every FormWiden someone waited for an opponent, anyone after FormAnyone.
const (
	FormWiden  = 30 * time.Second
	FormAnyone = 3 * time.Minute
)

// FormStep is how much two forms of the mode may differ at first, and how much more with
// every FormWiden of waiting: 5 points of the X01 average, 5 percentage points of the
// hit rate in around the clock and segment training, 0.3 marks per round in cricket.
func FormStep(mode game.Mode) float64 {
	switch mode {
	case game.ModeAroundTheClock, game.ModeSegmentTraining:
		return 0.05
	case game.ModeCricket:
		return 0.3
	}
	return 5
}

// FormWait is how long one side has to have waited for an opponent until two forms of the
// mode fit to play each other: 0 within one step, one FormWiden more for every further
// step, at most FormAnyone. As forms don't change while someone waits, the moment two fit
// is known in advance.
func FormWait(mode game.Mode, a, b float64) time.Duration {
	// A little slack, so 0.45 and 0.40 are one step of 0.05 despite rounding.
	steps := math.Ceil(math.Abs(a-b)/FormStep(mode) - 1e-9)
	if steps <= 1 {
		return 0
	}
	return min(time.Duration(steps-1)*FormWiden, FormAnyone)
}

// TournamentResult is what one player got out of a tournament that is over: stored like
// Result (table tournament_stats), once the last match is completed.
type TournamentResult struct {
	TournamentID int64
	PlayerID     int64
	Mode         game.Mode
	Discipline   game.Discipline
	Won          bool
}

// record is the part of the summary every mode counts in: X01 for any other mode.
func (s *Summary) record(mode game.Mode) *Record {
	switch mode {
	case game.ModeAroundTheClock:
		return &s.AroundTheClock.Record
	case game.ModeCricket:
		return &s.Cricket.Record
	case game.ModeSegmentTraining:
		return &s.SegmentTraining.Record
	}
	return &s.X01.Record
}

// AddTournamentResult adds a finished tournament of the player to the summary.
func (s *Summary) AddTournamentResult(t TournamentResult) {
	r := s.record(t.Mode)
	r.Tournaments++
	if t.Won {
		r.TournamentWins++
	}
}

// best returns the fewer darts, where 0 means none.
func best(current, darts int) int {
	if current == 0 || darts == 0 {
		return max(current, darts)
	}
	return min(current, darts)
}

// Quit is a running game or tournament a player left on their own (not because the time
// for their turns ran out, or their account was deleted), counted for them alone and not
// for the others in it. Leaving a game of a tournament counts as leaving the tournament,
// leaving a lobby doesn't count. Stored in the table quits when it happens.
type Quit struct {
	PlayerID   int64
	Tournament bool // TargetID is a tournament's, else a game's
	TargetID   int64
	Mode       game.Mode
	Discipline game.Discipline
}

// AddQuit adds a game or tournament the player left to the summary.
func (s *Summary) AddQuit(q Quit) {
	r := s.record(q.Mode)
	if q.Tournament {
		r.TournamentsLeft++
	} else {
		r.GamesLeft++
	}
}

// Any reports whether there is anything to show for the mode: a game played, or a game
// or tournament left.
func (r Record) Any() bool {
	return r.Games > 0 || r.GamesLeft > 0 || r.TournamentsLeft > 0
}

// Turns returns the turns per step of x01.TurnScores.
func (r Result) Turns() x01.Turns {
	return x01.Turns{r.Turns60, r.Turns100, r.Turns140, r.Turns170, r.Turns180}
}

func (r *Result) setTurns(t x01.Turns) {
	r.Turns60, r.Turns100, r.Turns140, r.Turns170, r.Turns180 = t[0], t[1], t[2], t[3], t[4]
}
