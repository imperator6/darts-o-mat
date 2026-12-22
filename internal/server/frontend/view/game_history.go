package view

import (
	"context"
	"slices"
	"strconv"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

const historyPageSize = 25

// GameHistory replaces just the history. Count visits from the start of
// the game so a new throw doesn't move the boundary between older pages.
// An absent cursor or one that reaches the latest visit resumes live updates.
func GameHistory(ctx context.Context, v service.GameView, end int) m.Component {
	return gameHistory(ctx, v, end, historyPageSize, false)
}

func gameHistory(ctx context.Context, v service.GameView, end, size int, preserve bool) m.Component {
	if v.State == nil {
		return m.Fragment()
	}
	total := v.State.TurnCount()
	if total == 0 {
		return m.Fragment()
	}
	if end <= 0 || end >= total || total <= size {
		end = total
	}
	start := max(0, end-size)
	texts := T(ctx)
	rows := make([]m.Component, 0, end-start)
	var scores []string
	var lastSet, lastLeg int
	showLegs := v.Game.Mode != game.ModeFreeThrow && (v.Game.Legs > 1 || v.Game.Sets > 1)
	addVisit := func(visit turn.Visit, cells ...m.Component) {
		if showLegs && (len(rows) == 0 || visit.Set != lastSet || visit.Leg != lastLeg) {
			rows = append(rows, legSeparator(texts, v, visit.Set, visit.Leg, 3+len(cells)))
		}
		lastSet, lastLeg = visit.Set, visit.Leg
		columns := make([]m.Component, 0, 3+len(cells))
		columns = append(columns,
			h.Td{Class: "py-2 text-white/50", Text: strconv.Itoa(visit.Round)},
			h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, visit.PlayerID)},
			h.Td{Class: "py-2"}.With(turnDartsList(texts, v, visit.Darts, visit.Complete)),
		)
		columns = append(columns, cells...)
		rows = append(rows, h.Tr{}.With(columns...))
	}
	switch st := v.State.(type) {
	case x01.State:
		scores = []string{texts.Points(), texts.Remaining()}
		for _, tr := range slices.Backward(st.Turns[start:end]) {
			points, rest := x01HistoryScore(texts, tr)
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right"}.With(points),
				h.Td{Class: "py-2 text-right"}.With(rest),
			)
		}
	case segmenttraining.State:
		shanghai := isShanghai(v.Game.Rules)
		heading := texts.Hits()
		if shanghai {
			heading = texts.Points()
		}
		scores = []string{heading, texts.Target()}
		for _, tr := range slices.Backward(st.Turns[start:end]) {
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(targetVisitScore(tr, shanghai))},
				h.Td{Class: "py-2 text-right"}.With(historyTarget(texts, tr)),
			)
		}
	case cricket.State:
		// Cut-throat points went to the opponents, so don't highlight them.
		cutThroat := st.Variant == cricket.VariantCutThroat
		heading := texts.Points()
		if cutThroat {
			heading = texts.PointsGiven()
		}
		scores = []string{texts.Marks(), heading}
		for _, tr := range slices.Backward(st.Turns[start:end]) {
			addVisit(tr.Visit,
				h.Td{Class: "py-2 text-right", Text: strconv.Itoa(sum(tr.Marks))},
				h.Td{Class: "py-2 text-right"}.With(h.Span{
					Class: h.ClassIf(tr.Points > 0 && !cutThroat, "font-number text-lg font-extrabold text-amber-300"),
					Text:  strconv.Itoa(tr.Points),
				}),
			)
		}
	case freethrow.State:
		for _, tr := range slices.Backward(st.Turns[start:end]) {
			addVisit(tr.Visit)
		}
	}
	if total <= size {
		return historyPanel(texts, rows, nil, scores...)
	}
	controls := historyControls(texts, v, start, end, total, size)
	panel := historyPanel(texts, rows, controls, scores...)
	history := h.Div{ID: "history"}
	if end < total {
		return history.With(h.Div{ID: "history-archive", Class: "peer"}.With(panel))
	}
	if !preserve {
		return history.With(panel)
	}
	// A board swap keeps an older page in place. Only show the fresh
	// history if there was no archive to preserve. Explicit navigation
	// replaces #history without this placeholder, releasing the archive.
	return history.With(
		h.Div{ID: "history-archive", Class: "peer", Ext: htmx.Attrs{Preserve: "true"}},
		h.Div{Class: "hidden peer-empty:block"}.With(panel),
	)
}

func historyControls(texts Texts, v service.GameView, start, end, total, size int) []m.Component {
	button := func(cursor int, label string) h.Button {
		url := gameURL(v.Game.ID, "/history")
		if cursor < total {
			url += "?end=" + strconv.Itoa(cursor)
		}
		return h.Button{
			Type: h.ButtonButton, Class: h.Classes(btnSecondary, btnSmall), Text: label,
			Ext: htmx.Attrs{
				Get:    url,
				Target: "#history",
				Swap:   htmx.OuterHTML,
				Sync:   "#history:drop",
			},
		}
	}
	var controls []m.Component
	if start > 0 {
		controls = append(controls, button(start, "← "+texts.OlderVisits()))
	}
	if end < total {
		newer := button(end+size, texts.NewerVisits()+" →")
		newer.Class += " ml-auto"
		controls = append(controls, newer)
	} else if !v.Completed && !v.Game.Aborted() {
		controls = append(controls, h.Span{Class: "text-sm text-emerald-300", Text: "● " + texts.Live()})
	}
	return controls
}

func historyPanel(t Texts, rows, controls []m.Component, scores ...string) m.Component {
	headings := []m.Component{
		h.Th{Class: "py-2 font-semibold", Text: t.Round()},
		h.Th{Class: "py-2 font-semibold", Text: t.Player()},
		h.Th{Class: "py-2 font-semibold", Text: t.Darts()},
	}
	for _, score := range scores {
		headings = append(headings, scoreHeading(score))
	}
	var nav m.Component = m.Fragment()
	if len(controls) > 0 {
		nav = h.Div{Class: "mt-3 flex items-center justify-between gap-3"}.With(controls...)
	}
	return panelSection("mt-6").With(
		h.H2{Class: "mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: t.History()},
		gameTable(headings, rows),
		nav,
	)
}

func x01HistoryScore(texts Texts, t x01.Turn) (m.Component, m.Component) {
	var score m.Component
	if t.Bust {
		score = h.Span{Class: "rounded-full bg-board-red/25 px-2 py-0.5 text-xs font-semibold text-red-300", Text: texts.Busted()}
	} else {
		score = h.Span{
			Class: h.ClassIf(t.Points >= 100, "font-number text-lg font-extrabold text-amber-300"),
			Text:  strconv.FormatUint(t.Points, 10),
		}
	}
	var rest m.Component
	if t.Checkout {
		rest = h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: "✓ " + texts.Checkout()}
	} else {
		rest = h.Text(strconv.FormatUint(t.Remaining, 10))
	}
	return score, rest
}

func historyTarget(texts Texts, t segmenttraining.Turn) m.Component {
	if t.Shanghai {
		return h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: texts.Shanghai() + "!"}
	}
	if t.Target.Number == 0 {
		return h.Span{Class: "rounded-full bg-amber-400 px-2 py-0.5 text-xs font-bold text-pub-950", Text: texts.Finished()}
	}
	if t.From.Number != 0 && t.Target != t.From {
		return m.Fragment(
			h.Span{Class: "text-white/40", Text: targetName(texts, t.From) + " →"},
			h.Text(" "),
			h.Span{Class: "font-number text-lg font-extrabold text-emerald-300", Text: targetName(texts, t.Target)},
		)
	}
	return h.Text(targetName(texts, t.Target))
}

// turnDartsList lists the darts of a turn in the history, with "…" while the player still
// throws it; an aborted game has no such turn.
func turnDartsList(t Texts, v service.GameView, darts []throw.Dart, complete bool) h.Span {
	links := make([]m.Component, 0, len(darts)+1)
	for _, d := range darts {
		links = append(links, dartLink(t, v, d))
	}
	if !complete && !v.Game.Aborted() {
		links = append(links, h.Span{Class: "text-white/40", Text: "…"})
	}
	return h.Span{Class: "inline-flex flex-wrap items-center gap-1.5"}.With(links...)
}

// dartLink shows a dart in the history; the player it belongs to can click it to correct it.
// Misses are red, darts that hit the target are green.
func dartLink(t Texts, v service.GameView, d throw.Dart) m.Component {
	if mayEditDart(v, d) {
		return h.A{
			Href:  "#",
			Title: t.Correct(),
			Class: h.Classes(
				"rounded-md px-1.5 py-0.5 font-semibold transition hover:ring-1 hover:ring-white/40",
				dartChipColors(v, d),
			),
			Ext:  htmx.Attrs{Get: dartEditURL(v, d), Target: "#board", Swap: htmx.OuterHTML},
			Text: gameDartLabel(t, v, d),
		}
	}
	return h.Span{
		Class: h.Classes("rounded-md px-1.5 py-0.5 font-semibold", dartChipColors(v, d)),
		Text:  gameDartLabel(t, v, d),
	}
}

// legSeparator heads the visits of a leg in the history.
func legSeparator(t Texts, v service.GameView, set, leg, columns int) h.Tr {
	st := v.Common()
	var value m.Component = m.Fragment()
	if v.Game.Sets > 1 {
		value = m.Fragment(
			h.Span{Class: "text-sky-300"}.With(
				h.Text(t.SetN(set)),
				durationTag(t, setDuration(st, set, leg)),
			),
			h.Text(" ·"),
		)
	}
	return h.Tr{}.With(
		h.Td{
			ColSpan: new(uint(columns)),
			Class:   "pt-4 pb-1 font-display text-lg font-extrabold uppercase tracking-wider text-amber-300",
		}.With(
			value,
			h.Text(t.LegN(leg)),
			durationTag(t, st.Times.Leg(set, leg).Duration()),
		),
	)
}

// durationTag shows how long a finished leg or set took, nothing while it goes on.
func durationTag(t Texts, d time.Duration) m.Component {
	if d > 0 {
		return h.Span{
			Class: "ml-1 font-number text-sm font-semibold normal-case tracking-normal text-white/50 tabular-nums",
			Title: t.Duration(clock(d)),
			Text:  "⏱ " + clock(d),
		}
	}
	return m.Fragment()
}
