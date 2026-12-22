package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/targets"
	"github.com/sj14/darts-o-mat/internal/server/domain/stats"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

func Stats(user string, summaries []stats.Summary, filter stats.Filter) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var panels []m.Component
		for i, s := range summaries {
			var reputation m.Component = m.Fragment()
			if s.Reputation.Total() > 0 {
				reputation = h.Span{Class: "ml-3 font-sans text-base font-normal normal-case text-white/60", Title: t.RatingsReceived(), Text: "👍 " + strconv.Itoa(s.Reputation.Up) + " · 👎 " + strconv.Itoa(s.Reputation.Down)}
			}
			// A game without a winner has no finished games and no figures, only its heatmap.
			var figures []m.Component
			if showMode(filter.Mode, game.ModeX01) && s.X01.Any() {
				figures = append(figures, h.Div{}.With(
					h.H3{Class: labelClass, Text: "X01"},
					h.Div{Class: "mb-3 grid grid-cols-3 gap-2"}.With(
						statTile(t.Decimal(s.X01.Average), t.Average3()),
						statTile(strconv.FormatUint(s.X01.HighestTurn, 10), t.Highest()),
						statTile(strconv.Itoa(s.X01.Turns.Of180()), t.Count180()),
					),
					h.Dl{Class: "divide-y divide-white/5 text-sm"}.With(
						statRow(t.GamesWinsLegs(), strconv.Itoa(s.X01.Games)+" / "+strconv.Itoa(s.X01.Wins)+" / "+strconv.Itoa(s.X01.Legs)),
						m.If(s.X01.Sets > 0, statRow(t.SetsWonLabel(), strconv.Itoa(s.X01.Sets))),
						m.If(s.X01.Tournaments > 0, statRow(t.TournamentsWon(), strconv.Itoa(s.X01.Tournaments)+" / "+strconv.Itoa(s.X01.TournamentWins))),
						statRow(t.Darts(), strconv.Itoa(s.X01.Darts)),
						statRow(turnCounts(s.X01.Turns)),
						statRow(t.HighestFinish(), orDash(s.X01.HighestCheckout > 0, strconv.FormatUint(s.X01.HighestCheckout, 10))),
						statRow(t.BestLeg(), orDash(s.X01.BestLeg > 0, t.NDarts(s.X01.BestLeg))),
						statRow(t.AvgLegTime(), orDash(s.X01.AvgLeg > 0, clock(s.X01.AvgLeg))),
						statRow(t.AvgGameTime(), orDash(s.X01.AvgGame > 0, clock(s.X01.AvgGame))),
						m.If(filter.Opponents == stats.AgainstPeople, statRow(t.LeftEarly(), strconv.Itoa(s.X01.GamesLeft)+" / "+strconv.Itoa(s.X01.TournamentsLeft))),
					),
				))
			}
			if showMode(filter.Mode, game.ModeSegmentTraining) && s.SegmentTraining.Any() {
				figures = append(figures, targetStats(t, s.SegmentTraining, filter))
			}
			if showMode(filter.Mode, game.ModeCricket) && s.Cricket.Any() {
				figures = append(figures, h.Div{}.With(
					h.H3{Class: labelClass, Text: t.Cricket()},
					h.Div{Class: "mb-3 grid grid-cols-3 gap-2"}.With(
						statTile(t.Decimal(s.Cricket.MPR), t.MPR()),
						statTile(strconv.Itoa(s.Cricket.Games), t.Games()),
						statTile(orDash(s.Cricket.BestLeg > 0, strconv.Itoa(s.Cricket.BestLeg)), t.BestLeg()),
					),
					h.Dl{Class: "divide-y divide-white/5 text-sm"}.With(
						statRow(t.GamesWinsLegs(), strconv.Itoa(s.Cricket.Games)+" / "+strconv.Itoa(s.Cricket.Wins)+" / "+strconv.Itoa(s.Cricket.Legs)),
						m.If(s.Cricket.Sets > 0, statRow(t.SetsWonLabel(), strconv.Itoa(s.Cricket.Sets))),
						m.If(s.Cricket.Tournaments > 0, statRow(t.TournamentsWon(), strconv.Itoa(s.Cricket.Tournaments)+" / "+strconv.Itoa(s.Cricket.TournamentWins))),
						statRow(t.DartsMarks(), strconv.Itoa(s.Cricket.Darts)+" / "+strconv.Itoa(s.Cricket.Marks)),
						statRow(t.BestLeg(), orDash(s.Cricket.BestLeg > 0, t.NDarts(s.Cricket.BestLeg))),
						statRow(t.AvgLegTime(), orDash(s.Cricket.AvgLeg > 0, clock(s.Cricket.AvgLeg))),
						statRow(t.AvgGameTime(), orDash(s.Cricket.AvgGame > 0, clock(s.Cricket.AvgGame))),
						m.If(filter.Opponents == stats.AgainstPeople, statRow(t.LeftEarly(), strconv.Itoa(s.Cricket.GamesLeft)+" / "+strconv.Itoa(s.Cricket.TournamentsLeft))),
					),
				))
			}
			showEmpty := filter.Mode != stats.TargetTraining && !filter.Mode.NoWinner() && len(figures) == 0
			panels = append(panels, panelSection("").With(
				h.H2{Class: "mb-4 font-display text-3xl font-extrabold uppercase tracking-wide text-board-cream"}.With(
					h.Text(displayName(ctx, s.Player)),
					m.If(i > 0, h.Span{Class: "font-sans text-base font-normal normal-case text-white/40", Text: t.GuestMark()}),
					reputation,
				),
				m.If(showEmpty, h.P{Class: "text-white/50", Text: t.NoFinishedGames()}),
				h.Div{Class: "grid gap-6 md:grid-cols-2"}.With(figures...),
				targetAccuracy(t, filter.Mode, s.TargetAttempts),
				heatmap(t, s.Heat),
			))
		}
		return pageLayout(ctx, t.NavStats(), user,
			pageTitle(t.NavStats(), t.StatsHint()),
			h.Div{ID: "stats", Class: "flex flex-col gap-6"}.With(
				modeFilter(t, filter),
				disciplineFilter(t, filter),
				opponentsFilter(t, filter),
				m.Fragment(panels...),
			),
		)
	})
}

// heatmap shows where the cameras saw a player's darts: the board, faded, under how
// densely they landed (heatImage).
func heatmap(t Texts, heat stats.Heat) m.Component {
	var image m.Component
	if heat.Darts == 0 {
		image = h.P{Class: "text-sm text-white/50", Text: t.HeatmapNone()}
	} else {
		image = m.Fragment(
			h.Div{Class: "mx-auto aspect-square w-full max-w-md"}.With(
				svg.SVG{ViewBox: boardViewBox, Class: "h-full w-full", Role: "img", Aria: &h.Aria{Label: t.Heatmap()}}.With(
					svg.Circle{CX: "228", CY: "228", R: "226", Fill: "#0b0c0f", Stroke: "#2b2e35", StrokeWidth: "3"},
					svg.G{Opacity: "0.3"}.With(
						m.For(boardFields, func(f boardField) svg.Path {
							return svg.Path{D: f.Path, Fill: f.Fill, Stroke: boardWire, StrokeWidth: "0.8"}
						}),
					),
					heatLayer(heat),
					m.For(boardNumbers, func(n boardNumber) svg.Text {
						return svg.Text{
							X:                n.X,
							Y:                n.Y,
							Fill:             "#e9dcc0",
							FillOpacity:      "0.7",
							FontSize:         "24",
							FontFamily:       "ui-sans-serif, system-ui, sans-serif",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							Text:             n.Text,
						}
					}),
				),
			),
			h.P{Class: "mt-2 text-center text-sm text-white/50", Text: t.HeatmapDarts(heat.Darts)},
		)
	}
	return h.Div{Class: "mt-6"}.With(
		h.H3{Class: labelClass, Text: t.Heatmap()},
		image,
	)
}

// heatLayer is the heatmap's image in the board's drawing, as the statistics page and the
// game page of a game without a winner lay it over the board. It takes no clicks.
func heatLayer(heat stats.Heat) m.Component {
	return svg.Image{
		Href:                heatImage(heat),
		X:                   heatPos,
		Y:                   heatPos,
		Width:               heatSize,
		Height:              heatSize,
		PreserveAspectRatio: "none",
		PointerEvents:       "none",
	}
}

// modeFilter narrows the statistics and the heatmaps down to the games of one mode, in
// its standard discipline.
func modeFilter(t Texts, f stats.Filter) m.Component {
	return h.Nav{Class: "flex flex-wrap items-center gap-2", Aria: &h.Aria{Label: t.NavStats()}}.With(
		statsFilterLink(statsURL(stats.Filter{Opponents: f.Opponents}), f.Mode == "", t.AllModes()),
		statsFilterLink(statsURL(stats.Filter{Mode: game.ModeX01, Opponents: f.Opponents}), f.Mode == game.ModeX01, "X01"),
		statsFilterLink(statsURL(stats.Filter{Mode: stats.TargetTraining, Opponents: f.Opponents}), f.ShowsTargetTraining(), t.TargetTraining()),
		statsFilterLink(statsURL(stats.Filter{Mode: game.ModeCricket, Opponents: f.Opponents}), f.Mode == game.ModeCricket, t.Cricket()),
		statsFilterLink(statsURL(stats.Filter{Mode: game.ModeFreeThrow, Opponents: f.Opponents}), f.Mode == game.ModeFreeThrow, t.FreeThrow()),
	)
}

// disciplineFilter chooses one discipline of the mode (see game.Discipline), only when
// the mode has more than one.
func disciplineFilter(t Texts, f stats.Filter) m.Component {
	if f.ShowsTargetTraining() {
		var trainingLinks []m.Component
		for _, d := range game.Disciplines(game.ModeSegmentTraining) {
			label := disciplineName(t, game.ModeSegmentTraining, d)
			if d == game.StandardDiscipline {
				label = t.SegmentTraining()
			}
			trainingLinks = append(trainingLinks, statsFilterLink(statsURL(stats.Filter{Mode: game.ModeSegmentTraining, Discipline: d, Opponents: f.Opponents}), f.Mode == game.ModeSegmentTraining && f.Discipline == d, label))
		}
		return h.Nav{Class: "flex flex-wrap items-center gap-2", Aria: &h.Aria{Label: t.Disciplines()}}.With(
			statsFilterLink(statsURL(stats.Filter{Mode: stats.TargetTraining, Opponents: f.Opponents}), f.Mode == stats.TargetTraining, t.AllTargetGames()),
			m.Fragment(trainingLinks...),
		)
	} else if disciplines := game.Disciplines(f.Mode); len(disciplines) > 1 {
		var disciplineLinks []m.Component
		for _, d := range disciplines {
			disciplineLinks = append(disciplineLinks, statsFilterLink(statsURL(stats.Filter{Mode: f.Mode, Discipline: d, Opponents: f.Opponents}), f.Discipline == d, disciplineName(t, f.Mode, d)))
		}
		return h.Nav{Class: "flex flex-wrap items-center gap-2", Aria: &h.Aria{Label: t.Disciplines()}}.With(
			m.Fragment(disciplineLinks...),
		)
	}
	return m.Fragment()
}

func targetAccuracy(t Texts, mode game.Mode, attempts targets.KindCounts) m.Component {
	if mode != stats.TargetTraining && len(attempts) == 0 {
		return m.Fragment()
	}
	var accuracy m.Component
	if len(attempts) == 0 {
		accuracy = h.P{Class: "text-sm text-white/50", Text: t.NoTargetAttempts()}
	} else {
		var rows []m.Component
		for _, segment := range []dartboard.Segment{dartboard.NoSegment, dartboard.Single, dartboard.Inner, dartboard.Outer, dartboard.Double, dartboard.Triple, dartboard.Bull} {
			if c := attempts[targets.Kind(segment)]; c.Attempts > 0 {
				rows = append(rows, statRow(segmentName(t, segment), fmtTargetAccuracy(t, c)))
			}
		}
		accuracy = m.Fragment(
			h.P{Class: hintClass, Text: t.TargetAccuracyHint()},
			h.Dl{Class: "divide-y divide-white/5 text-sm"}.With(rows...),
		)
	}
	return h.Div{Class: "mt-6"}.With(
		h.H3{Class: labelClass, Text: t.TargetAccuracy()},
		accuracy,
	)
}

// opponentsFilter shows the games against people or those against bots.
func opponentsFilter(t Texts, f stats.Filter) m.Component {
	return h.Nav{Class: "flex flex-wrap items-center gap-2", Aria: &h.Aria{Label: t.Opponents()}}.With(
		statsFilterLink(statsURL(stats.Filter{Mode: f.Mode, Discipline: f.Discipline, Opponents: stats.AgainstPeople}), f.Opponents == stats.AgainstPeople, t.AgainstPeople()),
		statsFilterLink(statsURL(stats.Filter{Mode: f.Mode, Discipline: f.Discipline, Opponents: stats.AgainstBots}), f.Opponents == stats.AgainstBots, t.AgainstBots()),
	)
}

func statsFilterLink(url string, selected bool, label string) m.Component {
	var aria *h.Aria
	if selected {
		aria = &h.Aria{Current: "true"}
	}
	return h.A{
		Href: url,
		Class: h.Classes(
			"rounded-xl border px-4 py-2 font-semibold transition",
			h.ClassIf(selected, "border-board-cream bg-board-cream text-pub-950"),
			h.ClassIf(!selected, "border-white/10 bg-pub-800 text-white/70 hover:border-white/30"),
		),
		Aria: aria,
		Ext:  htmx.Attrs{Get: url, Target: "#stats", Select: "#stats", Swap: htmx.OuterHTML, PushURL: "true"},
		Text: label,
	}
}

func targetStats(t Texts, s stats.TargetStats, filter stats.Filter) m.Component {
	return h.Div{}.With(
		h.H3{Class: labelClass, Text: t.SegmentTraining()},
		h.Div{Class: "mb-3 grid grid-cols-3 gap-2"}.With(
			statTile(t.Percent(s.HitRate), t.HitRate()),
			statTile(strconv.Itoa(s.Games), t.Games()),
			statTile(orDash(s.BestLeg > 0, strconv.Itoa(s.BestLeg)), t.BestLeg()),
		),
		h.Dl{Class: "divide-y divide-white/5 text-sm"}.With(
			statRow(t.GamesWinsLegs(), strconv.Itoa(s.Games)+" / "+strconv.Itoa(s.Wins)+" / "+strconv.Itoa(s.Legs)),
			m.If(s.Sets > 0, statRow(t.SetsWonLabel(), strconv.Itoa(s.Sets))),
			m.If(s.Tournaments > 0, statRow(t.TournamentsWon(), strconv.Itoa(s.Tournaments)+" / "+strconv.Itoa(s.TournamentWins))),
			statRow(t.DartsHits(), strconv.Itoa(s.Darts)+" / "+strconv.Itoa(s.Hits)),
			statRow(t.BestLeg(), orDash(s.BestLeg > 0, t.NDarts(s.BestLeg))),
			statRow(t.AvgLegTime(), orDash(s.AvgLeg > 0, clock(s.AvgLeg))),
			statRow(t.AvgGameTime(), orDash(s.AvgGame > 0, clock(s.AvgGame))),
			m.If(filter.Opponents == stats.AgainstPeople, statRow(t.LeftEarly(), strconv.Itoa(s.GamesLeft)+" / "+strconv.Itoa(s.TournamentsLeft))),
		),
	)
}
