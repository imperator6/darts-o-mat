package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/auth"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/aroundtheclock"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/frontend/view"
	"github.com/sj14/darts-o-mat/internal/server/service"
)

func (c *Controller) home(w http.ResponseWriter, r *http.Request) {
	c.renderHome(w, r, http.StatusOK, game.Mode(r.URL.Query().Get("mode")), view.Alert{}, nil)
}

// renderHome shows the start page, with the options of mode if one is selected.
func (c *Controller) renderHome(w http.ResponseWriter, r *http.Request, status int, mode game.Mode, failed view.Alert, submitted *game.Settings) {
	preset := ""
	if r.Method == http.MethodGet && mode == game.ModeSegmentTraining {
		preset = r.URL.Query().Get("preset")
	}
	if mode == game.ModeAroundTheClock {
		mode = game.ModeSegmentTraining
		preset = "around-the-clock"
	}
	if game.NewRules(mode) == nil {
		mode = ""
	}

	ctx := r.Context()
	m := view.HomeModel{Account: auth.Account(ctx), Mode: mode, Error: failed}
	var err error
	if submitted != nil {
		m.Settings = *submitted
	} else if mode != "" {
		if m.Settings, err = c.svc.NewSettings(ctx, m.Account, mode); err != nil {
			serverError(w, err)
			return
		}
	}
	switch preset {
	case "around-the-clock":
		rules := segmenttraining.ClockSettings()
		m.Settings.Rules = &rules
	case "shanghai":
		if rules := m.Settings.Rules.(*segmenttraining.Settings); !rules.Shanghai {
			shanghai := segmenttraining.ShanghaiSettings()
			m.Settings.Rules = &shanghai
		}
	default:
		if rules, ok := m.Settings.Rules.(*segmenttraining.Settings); ok && rules.Shanghai && submitted == nil {
			m.Settings.Rules = service.DefaultSettings(mode).Rules
		}
	}
	if m.Players, err = c.svc.Players(ctx, m.Account); err != nil {
		serverError(w, err)
		return
	}
	if m.Boards, err = c.svc.Boards(ctx, m.Account); err != nil {
		serverError(w, err)
		return
	}
	if m.Games, err = c.svc.ListGames(ctx, m.Account, 10); err != nil {
		serverError(w, err)
		return
	}
	if m.Invitations, err = c.svc.Invitations(ctx, m.Account); err != nil {
		serverError(w, err)
		return
	}
	if m.Friends, err = c.svc.Friends(ctx, m.Account); err != nil {
		serverError(w, err)
		return
	}
	if m.Tournaments, err = c.svc.ListTournaments(ctx, m.Account, 5); err != nil {
		serverError(w, err)
		return
	}
	if m.TournamentInvitations, err = c.svc.TournamentInvitations(ctx, m.Account); err != nil {
		serverError(w, err)
		return
	}
	render(w, r, status, view.Home(m))
}

// deleteGuest deletes a guest player from the settings, unless they are in a running game
// or tournament.
func (c *Controller) deleteGuest(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r, "id")
	if !ok {
		return
	}
	err := c.svc.DeleteGuest(r.Context(), auth.Account(r.Context()), id)
	if isNotFound(err) {
		http.NotFound(w, r)
		return
	}
	c.respondSettings(w, r, err)
}

// isHTMX reports whether htmx sent the request, which then wants a part of the page.
func isHTMX(r *http.Request) bool {
	return r.Header.Get("HX-Request") != ""
}

// createGame creates a game in its lobby, or a tournament of the game's settings if a
// format was chosen, and goes to it: players are added and invited there.
func (c *Controller) createGame(w http.ResponseWriter, r *http.Request) {
	g, err := gameFromForm(r)
	var boardID *int64
	if err == nil {
		boardID, err = boardFromForm(r)
	}
	playerID, _ := strconv.ParseInt(r.FormValue("player_id"), 10, 64) // empty: the own player
	format := tournament.Format(r.FormValue("format"))
	if err == nil {
		err = c.leaveFirst(r)
	}
	switch {
	case err != nil:
	case format != "":
		var v service.TournamentView
		t := tournament.Tournament{Format: format, Settings: g.Settings, Lobby: g.Lobby}
		if v, err = c.svc.CreateTournament(r.Context(), auth.Account(r.Context()), t, playerID, boardID); err == nil {
			http.Redirect(w, r, tournamentURL(v.Tournament.ID), http.StatusSeeOther)
			return
		}
	default:
		var v service.GameView
		if v, err = c.svc.CreateGame(r.Context(), auth.Account(r.Context()), g, playerID, boardID); err == nil {
			http.Redirect(w, r, gameURL(v.Game.ID), http.StatusSeeOther)
			return
		}
	}

	if !errors.Is(err, service.ErrInvalid) {
		serverError(w, err)
		return
	}
	texts := view.T(r.Context())
	msg := texts.ErrGameNotStarted()
	if text, ok := errorText(texts, err); ok {
		msg = text
	}
	var submitted *game.Settings
	rules, training := g.Rules.(*segmenttraining.Settings)
	if errors.Is(err, segmenttraining.ErrFinishSequence) || (training && rules.Shanghai) {
		submitted = &g.Settings
	}
	c.renderHome(w, r, http.StatusBadRequest, game.Mode(r.FormValue("mode")), c.offerRetry(r, err, alertOf(err, msg)), submitted)
}

// leaveFirst leaves the game or tournament that the form asks to leave first (leave_game,
// leave_tournament: the button of view.Retry). If that fails because of the game itself
// (it ended or was left meanwhile, …), the form goes on: what still keeps the player from
// the new seat, its own check tells.
func (c *Controller) leaveFirst(r *http.Request) error {
	ctx, acc := r.Context(), auth.Account(r.Context())
	var err error
	if id, ok := formID(r, "leave_game"); ok {
		_, err = c.svc.LeaveGame(ctx, acc, id)
	} else if id, ok := formID(r, "leave_tournament"); ok {
		_, err = c.svc.LeaveTournament(ctx, acc, id)
	}
	if canRetryAfterLeave(err) {
		return nil
	}
	return err
}

func canRetryAfterLeave(err error) bool {
	return errors.Is(err, service.ErrInvalid) || errors.Is(err, service.ErrNotFound) ||
		errors.Is(err, service.ErrForbidden) || errors.Is(err, service.ErrAborted) ||
		errors.Is(err, turn.ErrGameOver) || errors.Is(err, turn.ErrCantLeave)
}

// formID is the ID in the form's field, false without one.
func formID(r *http.Request, name string) (int64, bool) {
	id, err := strconv.ParseInt(r.FormValue(name), 10, 64)
	return id, err == nil
}

// offerRetry adds to the alert of a service.PlayerBusyError of the account's own player or
// guest the offer to leave where they are and send the form again (view.Retry), asking
// the same as the button to leave there.
func (c *Controller) offerRetry(r *http.Request, err error, a view.Alert) view.Alert {
	busy, ok := errors.AsType[service.PlayerBusyError](err)
	if !ok || !busy.Mine {
		return a
	}
	texts := view.T(r.Context())
	retry := view.Retry{Action: r.URL.Path, Form: r.PostForm}
	switch {
	case busy.GameID != 0:
		v, err := c.svc.Game(r.Context(), auth.Account(r.Context()), busy.GameID)
		if err != nil {
			return a
		}
		retry.Confirm = view.LeaveConfirm(texts, v)
	case busy.TournamentID != 0:
		retry.Confirm = texts.LeaveTournamentConfirm()
	default:
		return a
	}
	a.Retry = &retry
	return a
}

// gameFromForm reads the settings of the new game from the form.
func gameFromForm(r *http.Request) (game.Game, error) {
	if err := r.ParseForm(); err != nil {
		return game.Game{}, fmt.Errorf("%w: %w", service.ErrInvalid, err)
	}

	g := game.Game{Settings: game.Settings{Mode: game.Mode(r.FormValue("mode"))}}
	g.BullOff = r.FormValue("bull_off") != ""
	if r.FormValue("open") != "" {
		seats, err := strconv.Atoi(r.FormValue("seats"))
		if err != nil {
			return g, fmt.Errorf("%w: invalid number of players", service.ErrInvalid)
		}
		g.Seats = seats
		g.BoardOnly = r.FormValue("board_only") != ""
	}

	if s := r.FormValue("legs"); s != "" {
		legs, err := strconv.Atoi(s)
		if err != nil {
			return g, fmt.Errorf("%w: invalid legs", service.ErrInvalid)
		}
		g.Legs = legs
	}
	if s := r.FormValue("sets"); s != "" {
		sets, err := strconv.Atoi(s)
		if err != nil {
			return g, fmt.Errorf("%w: invalid sets", service.ErrInvalid)
		}
		g.Sets = sets
	}

	if s := r.FormValue("turn_seconds"); s != "" {
		seconds, err := strconv.Atoi(s)
		if err != nil {
			return g, fmt.Errorf("%w: invalid time per turn", service.ErrInvalid)
		}
		g.TurnSeconds = seconds
	}
	if s := r.FormValue("round_limit"); s != "" {
		limit, err := strconv.Atoi(s)
		if err != nil {
			return g, fmt.Errorf("%w: invalid round limit", service.ErrInvalid)
		}
		g.RoundLimit = limit
	}

	switch g.Mode {
	case game.ModeX01:
		score, err := strconv.ParseUint(r.FormValue("start_score"), 10, 64)
		if err != nil {
			return g, fmt.Errorf("%w: invalid start score", service.ErrInvalid)
		}
		var out x01.OutMode
		if err := out.UnmarshalText([]byte(r.FormValue("out_mode"))); err != nil {
			return g, fmt.Errorf("%w: %w", service.ErrInvalid, err)
		}
		g.Rules = &x01.Settings{StartScore: score, OutMode: out}
	case game.ModeAroundTheClock:
		g.Rules = &aroundtheclock.Settings{
			Bull:            r.FormValue("bull") != "",
			MultiplierSkips: r.FormValue("multiplier_skips") != "",
		}
	case game.ModeCricket:
		var variant cricket.Variant
		if err := variant.UnmarshalText([]byte(r.FormValue("variant"))); err != nil {
			return g, fmt.Errorf("%w: %w", service.ErrInvalid, err)
		}
		g.Rules = &cricket.Settings{Variant: variant, FromTen: r.FormValue("from_ten") != ""}
	case game.ModeFreeThrow:
		g.Rules = &freethrow.Settings{}
	case game.ModeSegmentTraining:
		goal := r.FormValue("hits")
		var hits int
		if goal != "all" && goal != "sequence" && goal != "shanghai" {
			n, err := strconv.Atoi(goal)
			if err != nil {
				return g, fmt.Errorf("%w: invalid hits", service.ErrInvalid)
			}
			hits = n
		}
		rules := &segmenttraining.Settings{
			Order:          r.FormValue("order"),
			Personal:       r.FormValue("personal") != "",
			Bull:           r.FormValue("bull") != "",
			AllTargets:     goal == "all",
			FinishSequence: goal == "sequence",
			Single:         r.FormValue("single") != "",
			Any:            r.FormValue("any") != "",
			Inner:          r.FormValue("inner") != "",
			Outer:          r.FormValue("outer") != "",
			Double:         r.FormValue("double") != "",
			Triple:         r.FormValue("triple") != "",
			Hits:           hits,
		}
		if goal == "shanghai" {
			shanghai := segmenttraining.ShanghaiSettings()
			rules = &shanghai
		}
		for name, dst := range map[string]*int{"first": &rules.First, "last": &rules.Last, "after_hits": &rules.AfterHits} {
			if value := r.FormValue(name); value != "" {
				n, err := strconv.Atoi(value)
				if err != nil {
					return g, fmt.Errorf("%w: invalid %s", service.ErrInvalid, name)
				}
				*dst = n
			}
		}
		rules.MultiplierSkips = rules.CanSkip() && r.FormValue("multiplier_skips") != ""
		g.Rules = rules
	}
	return g, nil
}

// showHomeFriends answers the start page's list of friends, which asks every 30 seconds so
// their presence stays current.
func (c *Controller) showHomeFriends(w http.ResponseWriter, r *http.Request) {
	list, err := c.svc.Friends(r.Context(), auth.Account(r.Context()))
	if err != nil {
		serverError(w, err)
		return
	}
	render(w, r, http.StatusOK, view.HomeFriends(list.Friends))
}

func (c *Controller) trainingGoal(w http.ResponseWriter, r *http.Request) {
	g, err := gameFromForm(r)
	rules, ok := g.Rules.(*segmenttraining.Settings)
	if err != nil || !ok {
		w.WriteHeader(http.StatusOK)
		return
	}
	render(w, r, http.StatusOK, view.TrainingPreview(*rules, g.Settings.WithDefaults().RoundLimit))
}
