package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

type LobbiesModel struct {
	Account account.Account
	Lobbies []service.OpenLobby // those that pass the filter
	Total   int                 // all open ones, with or without the filter
	Filter  service.LobbyFilter
	Boards  []service.BoardView
	Error   Alert // why joining failed, if it did
}

// Lobbies is the page of the open games and tournaments to join, with filters to pick a
// fitting one. Changing a filter reloads the filter and the list via htmx (and keeps the
// filter in the address): the filter shows the settings of the mode chosen, and htmx keeps
// the focus on the select by its id. The list also refreshes itself, as others open and
// fill games all the time. Without JavaScript the filter form is a plain GET form.
func Lobbies(model LobbiesModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return pageLayout(ctx, t.OpenGames(), model.Account.Username,
			pageTitle(t.OpenGames(), t.LobbiesHint()),
			alert(model.Error),
			panelSection("mb-6").With(quickMatch(t, boardsOfViews(model.Boards))),
			h.Div{ID: "lobbies"}.With(
				panelSection("mb-6").With(lobbyFilter(model.Filter)),
				lobbyList(ctx, model),
			),
		)
	})
}

// quickMatch finds an opponent of about the same strength with fixed rules: into a game
// that waits, or a new one to wait in.
func quickMatch(t Texts, boards []board.Board) m.Component {
	return h.Form{Method: h.MethodPost, Action: "/lobbies/quick", Class: "flex flex-col gap-3"}.With(
		sectionTitle(t.QuickMatch()),
		h.P{Class: hintClass, Text: t.QuickMatchHint()},
		h.Div{Class: "flex flex-wrap items-center gap-2"}.With(
			h.Select{Name: "mode", Class: h.Classes(inputClass, "w-auto! py-2!"), Aria: &h.Aria{Label: t.GameMode()}}.With(
				h.Option{Value: new(string(game.ModeX01)), Text: "X01"},
				h.Option{Value: new(string(game.ModeSegmentTraining) + ":" + string(game.TrainingClock)), Text: t.AroundTheClock()},
				h.Option{Value: new(string(game.ModeSegmentTraining)), Text: t.SegmentTraining()},
				h.Option{Value: new(string(game.ModeCricket)), Text: t.Cricket()},
			),
			boardSelect(t, boards, false),
			h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.FindOpponent()},
		),
	)
}

// lobbyFilter is the form with a choice per setting of a game; "any" leaves it out.
func lobbyFilter(f service.LobbyFilter) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var modeFields m.Component = m.Fragment()
		switch rules := f.Rules.(type) {
		case service.X01Filter:
			modeFields = m.Fragment(
				filterSelect(t, "start_score", t.StartScore(), strconv.FormatUint(rules.StartScore, 10), []filterOption{{"301", "301"}, {"501", "501"}, {"701", "701"}}),
				filterSelect(t, "out_mode", t.CheckOutWith(), textValue(rules.OutMode), []filterOption{
					{"single", t.AnyDart()},
					{"double", t.Double()},
					{"master", t.DoubleOrTriple()},
				}),
			)
		case service.SegmentTrainingFilter:
			changes := []filterOption{{service.TrainingEachRound, trainingChangeLabel(t, 0)}}
			for steps := 1; steps <= segmenttraining.MaxHits; steps++ {
				changes = append(changes, filterOption{strconv.Itoa(steps), trainingChangeLabel(t, steps)})
			}
			modeFields = m.Fragment(
				filterSelect(t, "inner", t.Inner(), string(rules.Inner), yesNoOptions(t)),
				filterSelect(t, "outer", t.Outer(), string(rules.Outer), yesNoOptions(t)),
				filterSelect(t, "single", t.Single(), string(rules.Single), yesNoOptions(t)),
				filterSelect(t, "double", t.Double(), string(rules.Double), yesNoOptions(t)),
				filterSelect(t, "triple", t.Triple(), string(rules.Triple), yesNoOptions(t)),
				filterSelect(t, "any", t.AnyField(), string(rules.Any), yesNoOptions(t)),
				filterSelect(t, "hits", t.HitsToWin(), filterValue(rules.Hits), hitOptions),
				filterSelect(t, "first", t.TrainingStart(), filterValue(rules.First), numberOptions(1, 20)),
				filterSelect(t, "last", t.TrainingEnd(), filterValue(rules.Last), numberOptions(1, 20)),
				filterSelect(t, "order", t.TrainingOrder(), rules.Order, trainingOrders(t, service.RandomTrainingOrder)),
				filterSelect(t, "personal", t.TrainingPersonal(), string(rules.Personal), yesNoOptions(t)),
				filterSelect(t, "bull", t.Bull(), string(rules.Bull), yesNoOptions(t)),
				filterSelect(t, "after_hits", t.TrainingSwitch(), rules.Change, changes),
				filterSelect(t, "all_targets", t.TrainingAll(), string(rules.AllTargets), yesNoOptions(t)),
				filterSelect(t, "finish_sequence", t.TrainingFinishSequence(), string(rules.FinishSequence), yesNoOptions(t)),
				filterSelect(t, "shanghai", t.Shanghai(), string(rules.Shanghai), yesNoOptions(t)),
				filterSelect(t, "multiplier_skips", t.FilterSkips(), string(rules.MultiplierSkips), yesNoOptions(t)),
			)
		case service.CricketFilter:
			modeFields = m.Fragment(
				filterSelect(t, "variant", t.CricketVariant(), textValue(rules.Variant), []filterOption{
					{textValue(cricket.VariantStandard), cricketVariantName(t, cricket.VariantStandard)},
					{textValue(cricket.VariantCutThroat), cricketVariantName(t, cricket.VariantCutThroat)},
				}),
				filterSelect(t, "from_ten", t.CricketNumbers(), string(rules.FromTen), []filterOption{
					{string(service.No), cricketNumbersName(t, false)},
					{string(service.Yes), cricketNumbersName(t, true)},
				}),
			)
		}
		return h.Form{
			ID:     "lobby-filter",
			Method: h.MethodGet,
			Action: "/lobbies",
			Ext:    htmx.Attrs{Get: "/lobbies", Trigger: "change", Target: "#lobbies", Select: "#lobbies", Swap: htmx.OuterHTML, PushURL: "true"},
		}.With(
			h.Div{Class: "grid grid-cols-2 gap-3 lg:grid-cols-4"}.With(
				filterSelect(t, "format", t.GameFormat(), f.Format, []filterOption{
					{service.FormatGame, t.SingleGame()},
					{string(tournament.Knockout), "🏆 " + t.Knockout()},
					{string(tournament.RoundRobin), "🏆 " + t.RoundRobin()},
				}),
				filterSelect(t, "mode", t.GameMode(), string(f.Mode), []filterOption{
					{string(game.ModeX01), "X01"},
					{string(game.ModeSegmentTraining), t.TargetTraining()},
					{string(game.ModeCricket), t.Cricket()},
				}),
				modeFields,
				filterSelect(t, "legs", t.Legs(), filterValue(f.Legs), numberOptions(1, 5)),
				filterSelect(t, "sets", t.Sets(), filterValue(f.Sets), append([]filterOption{{"1", t.NoSets()}}, numberOptions(2, 5)...)),
				filterSelect(t, "bull_off", t.BullOff(), string(f.BullOff), yesNoOptions(t)),
				filterSelect(t, "board_only", t.BoardRequired(), string(f.BoardOnly), yesNoOptions(t)),
				filterSelect(t, "form", t.Strength(), formValue(f.Fits), []filterOption{
					{string(service.Yes), t.AboutMine()},
				}),
			),
			h.Noscript{}.With(h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, "mt-3"), Text: "OK"}),
		)
	})
}

// filterSelect is a select with "any" first. "0" counts as none, so a start score that is 0
// doesn't select anything.
func filterSelect(t Texts, name, label, current string, options []filterOption) m.Component {
	return h.Label{Class: "flex flex-col gap-1"}.With(
		h.Span{Class: "text-xs font-semibold uppercase tracking-widest text-white/50", Text: label},
		h.Select{ID: "filter-" + name, Name: name, Class: h.Classes(inputClass, "py-2!")}.With(
			h.Option{Value: new(""), Selected: current == "" || current == "0", Text: t.FilterAny()},
			m.For(options, func(o filterOption) h.Option {
				return h.Option{Value: new(o.Value), Selected: current == o.Value, Text: o.Label}
			}),
		),
	)
}

// lobbyList is what the filter narrows down. It polls the page with the filter's values
// every 20 seconds, unless the visitor is in the middle of choosing a board.
func lobbyList(ctx context.Context, model LobbiesModel) m.Component {
	t := T(ctx)
	var summary m.Component = m.Fragment()
	if model.Filter.Active() && model.Total > 0 {
		summary = h.P{Class: "mb-3 flex flex-wrap items-center gap-x-4 text-sm text-white/60"}.With(
			h.Text(t.LobbiesShown(len(model.Lobbies), model.Total)),
			h.A{Href: "/lobbies", Class: linkClass, Text: t.FilterReset()},
		)
	}
	var list m.Component
	switch {
	case model.Total == 0:
		list = h.P{Class: "text-white/50", Text: t.NoOpenGames()}
	case len(model.Lobbies) == 0:
		list = h.P{Class: "text-white/50", Text: t.NoMatchingGames()}
	default:
		list = h.Ul{Class: "divide-y divide-white/10"}.With(
			m.For(model.Lobbies, func(l service.OpenLobby) m.Component {
				return lobbyRow(ctx, l, boardsOfViews(model.Boards))
			}),
		)
	}
	return h.Div{
		ID: "lobby-list",
		Ext: htmx.Attrs{
			Get:     "/lobbies",
			Trigger: "every 20s [!document.querySelector('#lobby-list :focus')]",
			Include: "#lobby-filter",
			Target:  "this",
			Select:  "#lobby-list",
			Swap:    htmx.OuterHTML,
		},
	}.With(
		summary,
		panelSection("").With(list),
	)
}

// lobbyRow is an open game or tournament with who is in, what is played, how long it is
// still offered, and the way to join.
func lobbyRow(ctx context.Context, l service.OpenLobby, boards []board.Board) m.Component {
	t := T(ctx)
	title := modeLabel(t, l.Settings)
	detail := lobbyPlayers(ctx, l)
	if l.Tournament {
		detail = title + " ·" + detail
		title = "🏆 " + formatName(t, l.Format)
	}
	detail += " · " + t.PlayersOfSeats(len(l.Joined), l.Seats) + " · " + waiting(t, l)
	var badges m.Component = m.Fragment()
	if l.BoardOnly || l.Settings.BullOff || l.Settings.TurnSeconds > 0 || l.Settings.RoundLimit < game.MaxRoundLimit {
		badges = h.Div{Class: "mt-1 flex flex-wrap gap-1.5"}.With(
			m.If(l.BoardOnly, statusBadge("📷 "+t.BoardRequired(), "bg-board-green/25 text-emerald-300")),
			m.If(l.Settings.BullOff, statusBadge(t.BullOff(), "bg-board-red/25 text-red-300")),
			m.If(l.Settings.TurnSeconds > 0, statusBadge(t.TurnTime(l.Settings.TurnSeconds), "bg-white/10 text-white/60")),
			m.If(l.Settings.RoundLimit < game.MaxRoundLimit, statusBadge(t.MaxRounds(l.Settings.RoundLimit), "bg-white/10 text-white/60")),
		)
	}
	var boardField m.Component
	if l.BoardOnly && len(boards) == 0 {
		boardField = h.Span{Class: "text-sm text-white/50", Text: t.NeedsBoard()}
	} else {
		boardField = boardSelect(t, boards, l.BoardOnly)
	}
	return h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
		h.Div{}.With(
			h.Div{Class: "font-display text-2xl font-semibold uppercase", Text: title},
			h.Div{Class: "text-sm text-white/50", Text: detail},
			badges,
		),
		h.Form{Method: h.MethodPost, Action: joinURL(l), Class: "flex items-center gap-2"}.With(
			boardField,
			h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Disabled: l.BoardOnly && len(boards) == 0, Text: t.JoinLobby()},
		),
	)
}
