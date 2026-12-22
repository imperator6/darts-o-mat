package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func fieldset(label string, fields ...m.Component) h.Fieldset {
	return h.Fieldset{}.With(h.Legend{Class: labelClass, Text: label}).With(fields...)
}

func chips(children ...m.Component) h.Div {
	return h.Div{Class: "flex flex-wrap gap-2"}.With(children...)
}

func numberChoices(name string, values []int, selected int) m.Component {
	return m.For(values, func(n int) h.Label {
		value := strconv.Itoa(n)
		return choice(name, value, value, selected == n)
	})
}

// Mode and preset links replace just the start form, with full navigation as fallback.
func modeLink(url string) h.A {
	return h.A{Href: url, Ext: htmx.Attrs{
		Get: url, Target: "#new-game", Select: "#new-game", Swap: htmx.OuterHTML, PushURL: "true",
	}}
}

func modeTile(mode, selected game.Mode, title, description, symbol string) h.A {
	link := modeLink("/?mode=" + string(mode))
	colors := "border-white/10 bg-pub-800 hover:border-white/30"
	if mode == selected {
		colors = "border-board-green bg-board-green/15 [--glow-color:var(--color-board-green)] animate-glow"
		link.Aria = &h.Aria{Current: "true"}
	}
	link.Class = h.Classes("group relative block rounded-2xl border p-4 transition-colors", colors)
	return link.With(
		h.Div{Class: "pointer-events-none absolute right-3 bottom-1 font-display text-6xl leading-none font-extrabold text-white/5 transition-colors group-hover:text-white/10", Text: symbol},
		h.Div{Class: "font-display text-3xl font-extrabold uppercase", Text: title},
		h.Div{Class: "mt-1 text-sm text-white/60", Text: description},
	)
}

func newGame(model HomeModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return h.Div{ID: "new-game"}.With(
			panelSection("flex flex-col gap-5").With(
				h.H2{Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream", Text: t.NewGame()},
				h.Div{Class: "grid gap-3 sm:grid-cols-2"}.With(
					modeTile(game.ModeX01, model.Mode, "X01", t.X01Description(), "501"),
					modeTile(game.ModeSegmentTraining, model.Mode, t.TargetTraining(), t.SegmentTrainingDescription(), "T20"),
					modeTile(game.ModeCricket, model.Mode, t.Cricket(), t.CricketDescription(), t.CricketFifteenToTwenty()),
					modeTile(game.ModeFreeThrow, model.Mode, t.FreeThrow(), t.FreeThrowDescription(), "∞"),
				),
				startForm(t, model),
			),
		)
	})
}

func startForm(t Texts, model HomeModel) m.Component {
	s := model.Settings
	var title string
	var presets, rules m.Component = m.Fragment(), m.Fragment()
	switch model.Mode {
	case game.ModeX01:
		title = "X01"
		r := rulesOf[x01.Settings](s)
		rules = h.Div{Class: "grid gap-5 sm:grid-cols-2"}.With(
			fieldset(t.StartScore(), chips(numberChoices("start_score", []int{301, 501, 701}, int(r.StartScore)))),
			fieldset(t.CheckOutWith(), chips(
				choice("out_mode", "single", t.AnyDart(), r.OutMode == x01.OutModeSingle),
				choice("out_mode", "double", t.Double(), r.OutMode == x01.OutModeDouble),
				choice("out_mode", "master", t.DoubleOrTriple(), r.OutMode == x01.OutModeMaster),
			)),
		)
	case game.ModeSegmentTraining:
		title = modeName(t, s)
		presets = fieldset(t.TrainingPresets(), chips(
			trainingPresetLink("around-the-clock", t.AroundTheClock()),
			trainingPresetLink("shanghai", t.Shanghai()),
		))
		rules = trainingRules(t, rulesOf[segmenttraining.Settings](s), s.WithDefaults().RoundLimit)
	case game.ModeCricket:
		title = t.Cricket()
		r := rulesOf[cricket.Settings](s)
		rules = m.Fragment(
			fieldset(t.CricketVariant(),
				chips(m.For([]cricket.Variant{cricket.VariantStandard, cricket.VariantCutThroat}, func(v cricket.Variant) h.Label {
					return choice("variant", textValue(v), cricketVariantName(t, v), r.Variant == v)
				})),
				h.P{Class: hintClass, Text: t.CricketVariantHint()},
			),
			h.Div{Class: "group/numbers"}.With(fieldset(t.CricketNumbers(),
				chips(
					choice("from_ten", "", cricketNumbersName(t, false), !r.FromTen),
					choice("from_ten", "yes", cricketNumbersName(t, true), r.FromTen),
				),
				h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value=''])]/numbers:block"), Text: t.CricketNumbersHint()},
			)),
		)
	case game.ModeFreeThrow:
		title = t.FreeThrow()
	default:
		return h.P{Class: "text-white/50", Text: t.ChooseMode()}
	}
	return m.Fragment(presets, h.Form{Method: h.MethodPost, Action: "/games", Class: "flex flex-col gap-5"}.With(
		h.Input{Type: h.InputHidden, Name: "mode", Value: new(string(model.Mode))},
		rules,
		m.If(!model.Mode.NoWinner(), legsChoice(t, s)),
		boardChoice(t, model.Boards),
		moreOptions(t, model),
		h.Div{}.With(h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, btnLarge), Text: t.StartMode(title)}),
	))
}

func legsChoice(t Texts, s game.Settings) h.Div {
	return h.Div{Class: "grid gap-5 sm:grid-cols-2"}.With(
		h.Div{Class: "group/legs"}.With(fieldset(t.LegsToWin(),
			chips(numberChoices("legs", []int{1, 2, 3, 4, 5}, s.Legs)),
			h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value='1'])]/legs:block"), Text: t.LegsHint()},
		)),
		h.Div{Class: "group/sets"}.With(fieldset(t.SetsToWin(),
			chips(choice("sets", "1", t.NoSets(), s.Sets == 1), numberChoices("sets", []int{2, 3, 4, 5}, s.Sets)),
			h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value='1'])]/sets:block"), Text: t.SetsHint()},
		)),
	)
}

// Keep the preselected board outside the collapsible options.
func boardChoice(t Texts, boards []service.BoardView) m.Component {
	if len(boards) == 0 {
		return m.Fragment()
	}
	selected := defaultBoard(boardsOfViews(boards))
	return fieldset(t.Board(), chips(
		choice("board_id", "", t.NoBoard(), selected == 0),
		m.For(boards, func(b service.BoardView) h.Label {
			return choice("board_id", strconv.FormatInt(b.ID, 10), boardChoiceLabel(t, b), b.ID == selected)
		}),
	))
}

// Show non-default settings immediately. Closed details still submit their fields.
func moreOptions(t Texts, model HomeModel) h.Details {
	s := model.Settings
	open := s.BullOff || s.TurnSeconds != 0 || s.RoundLimit != game.MaxRoundLimit
	return h.Details{Class: "group/more", Open: open}.With(
		h.Summary{Class: "cursor-pointer list-none text-sm font-semibold uppercase tracking-widest text-white/50 hover:text-white/80 [&::-webkit-details-marker]:hidden"}.With(
			h.Span{Class: "group-open/more:hidden", Text: "▸ " + t.MoreOptions()},
			h.Span{Class: "hidden group-open/more:inline", Text: "▾ " + t.MoreOptions()},
		),
		h.Div{Class: "mt-5 flex flex-col gap-5"}.With(
			m.If(!model.Mode.NoWinner(), h.Div{Class: "group/format"}.With(fieldset(t.GameFormat(),
				chips(
					choice("format", "", t.SingleGame(), true),
					choice("format", "knockout", "🏆 "+t.Knockout(), false),
					choice("format", "round_robin", "🏆 "+t.RoundRobin(), false),
				),
				h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value=''])]/format:block"), Text: t.TournamentHint(tournament.MinPlayers, tournament.MaxPlayers)},
			))),
			h.Div{Class: "grid gap-5 sm:grid-cols-2"}.With(
				m.If(!s.Mode.NoWinner(), fieldset(t.WhoStarts(),
					checkboxLabel("bull-off", "bull_off", "on", s.BullOff,
						h.Text(t.BullOff()+" "), h.Span{Class: "text-white/40", Text: t.BullOffOptionHint()},
					),
				)),
				h.Div{Class: "group/turn"}.With(fieldset(t.TurnLimit(),
					chips(
						choice("turn_seconds", "0", t.NoTurnLimit(), s.TurnSeconds == 0),
						m.For([]int{30, 60, 120, 300}, func(n int) h.Label {
							return choice("turn_seconds", strconv.Itoa(n), t.TurnTime(n), s.TurnSeconds == n)
						}),
					),
					h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value='0'])]/turn:block"), Text: t.TurnLimitHint(game.MaxSkips)},
				)),
			),
			h.Div{Class: "group/rounds"}.With(fieldset(t.RoundLimit(),
				chips(numberChoices("round_limit", roundLimits, s.RoundLimit)),
				h.P{Class: h.Classes(hintClass, "hidden group-has-[:checked:not([value='100'])]/rounds:block"), Text: t.RoundLimitHint()},
			)),
			participants(t, model),
		),
	)
}

func participants(t Texts, model HomeModel) m.Component {
	return m.Fragment(
		m.If(len(model.Players) > 1, fieldset(t.Players(),
			h.Select{Name: "player_id", Class: h.Classes(inputClass, "w-auto!"), Aria: &h.Aria{Label: t.Players()}}.With(
				m.For(model.Players, func(p player.Player) h.Option {
					return h.Option{Value: new(strconv.FormatInt(p.ID, 10)), Text: p.Name}
				}),
			),
			h.P{Class: hintClass, Text: t.FirstPlayerHint()},
		)),
		m.If(!model.Mode.NoWinner(), h.Div{Class: "group/open"}.With(fieldset(t.Strangers(),
			checkboxLabel("open", "open", "on", false, h.Text(t.AllowStrangers())),
			h.Div{Class: "hidden group-has-[#open:checked]/open:block"}.With(
				h.Label{Class: "mt-2 flex flex-wrap items-center gap-3 px-2 text-sm text-white/70", Text: t.StrangerSeats()}.With(
					h.Input{Type: h.InputNumber, Name: "seats", Min: "2", Max: "32", Value: new("2"), Class: h.Classes(inputClass, "w-24!")},
				),
				h.Div{Class: "mt-2"}.With(checkboxLabel("board-only", "board_only", "on", false, h.Text(t.BoardOnlyOption()))),
				h.P{Class: hintClass, Text: t.StrangersHint()},
				h.P{Class: hintClass, Text: t.BoardOnlyHint()},
			),
		))),
	)
}
