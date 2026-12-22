package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/freethrow"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/x01"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

// gameStats shows the statistics of all players in this game.
func gameStats(ctx context.Context, v service.GameView) m.Component {
	if v.State == nil || v.State.TurnCount() == 0 {
		return m.Fragment()
	}
	t := T(ctx)
	headings := []m.Component{h.Th{Class: "py-2 font-semibold", Text: t.Player()}}
	var rows []m.Component
	addPlayer := func(id int64, values ...string) {
		cells := make([]m.Component, 0, len(values)+1)
		cells = append(cells, h.Td{Class: "py-2 font-semibold", Text: playerName(ctx, v, id)})
		for _, value := range values {
			cells = append(cells, h.Td{Class: "py-2 text-right", Text: value})
		}
		rows = append(rows, h.Tr{}.With(cells...))
	}
	switch st := v.State.(type) {
	case x01.State:
		headings = append(headings,
			h.Th{Class: "py-2 text-right font-semibold", Title: t.AverageHint(), Text: "Ø"},
			scoreHeading(t.Darts()), scoreHeading(t.Highest()),
		)
		for i := range x01.TurnScores {
			headings = append(headings, scoreHeading(turnLabel(i)))
		}
		for _, ps := range st.Players {
			values := []string{t.Decimal(ps.Stats.Average), strconv.Itoa(ps.Stats.Darts), strconv.FormatUint(ps.Stats.HighestTurn, 10)}
			for _, n := range ps.Stats.Turns {
				values = append(values, strconv.Itoa(n))
			}
			addPlayer(ps.PlayerID, values...)
		}
	case segmenttraining.State:
		headings = append(headings, scoreHeading(t.Darts()), scoreHeading(t.Hits()), scoreHeading(t.HitRate()))
		for _, ps := range st.Players {
			addPlayer(ps.PlayerID, strconv.Itoa(ps.Stats.Darts), strconv.Itoa(ps.Stats.Hits), t.Percent(ps.Stats.HitRate))
		}
	case cricket.State:
		headings = append(headings, scoreHeading(t.DartsMarks()), scoreHeading(t.MPR()))
		for _, ps := range st.Players {
			addPlayer(ps.PlayerID, strconv.Itoa(ps.Stats.Darts)+" / "+strconv.Itoa(ps.Stats.Marks), t.Decimal(ps.Stats.MPR))
		}
	case freethrow.State:
		headings = append(headings, scoreHeading(t.Darts()))
		for _, ps := range st.Players {
			addPlayer(ps.PlayerID, strconv.Itoa(ps.Stats.Darts))
		}
	}
	var heatmaps []m.Component
	for _, id := range v.Game.PlayerIDs() {
		if heat := gameHeat(v, id); heat.Darts > 0 {
			heatmaps = append(heatmaps, h.Div{Class: "mt-6"}.With(
				h.H3{Class: "font-display text-xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, id)},
				heatmap(t, heat),
			))
		}
	}
	return panelSection("mt-6").With(
		h.H2{
			Class: "mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
			Text:  t.Statistics(),
		},
		gameTable(headings, rows),
		m.Fragment(heatmaps...),
	)
}

// ratePlayers lets the viewer give the other players of a finished game a thumb; the one
// chosen is highlighted, choosing the other replaces it.
func ratePlayers(ctx context.Context, v service.GameView, players []player.Player) m.Component {
	t := T(ctx)
	return panelSection("mb-6").With(
		h.H3{Class: labelClass, Text: t.RatePlayers()},
		h.Ul{Class: "divide-y divide-white/5"}.With(
			m.For(players, func(p player.Player) h.Li {
				up, rated := v.Ratings[p.ID]
				return h.Li{Class: "flex items-center justify-between gap-3 py-2"}.With(
					h.Span{Class: "font-semibold", Text: displayName(ctx, p)},
					h.Span{Class: "flex gap-2"}.With(
						thumbButton(t, v.Game.ID, p.ID, true, rated && up),
						thumbButton(t, v.Game.ID, p.ID, false, rated && !up),
					),
				)
			}),
		),
		h.P{Class: hintClass, Text: t.RatePlayersHint()},
	)
}

func thumbButton(t Texts, gameID, playerID int64, up, chosen bool) m.Component {
	title, label := t.ThumbDown(), "👎"
	if up {
		title, label = t.ThumbUp(), "👍"
	}
	return h.Button{
		Type: h.ButtonButton,
		Class: h.Classes(
			"rounded-xl border px-3 py-1.5 text-xl transition active:scale-95",
			h.ClassIf(chosen, "border-board-cream bg-board-cream/20"),
			h.ClassIf(!chosen, "border-white/10 bg-pub-800 hover:border-white/30"),
		),
		Title: title,
		Aria:  &h.Aria{Pressed: strconv.FormatBool(chosen), Label: title},
		Ext: htmx.Attrs{
			Post:   gameURL(gameID, "/ratings/"+strconv.FormatInt(playerID, 10)),
			Vals:   thumbValue(up),
			Target: "#board",
			Swap:   htmx.OuterHTML,
		},
		Text: label,
	}
}
