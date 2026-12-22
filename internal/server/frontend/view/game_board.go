package view

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

// dartboardView draws the board with the darts of the current turn and the fields to
// hit (around the clock, segment training, cricket), or in a game without a winner with the heatmap of the
// player who is up (boardHeat). With an action (boardAction) a click on a field posts
// the dart there like the keypad does, a click on the black ring around them a miss
// beside the number; the layers above the fields don't take clicks. The board is for
// mouse and touch: keyboard and screen readers use the keypad.
func dartboardView(v service.GameView, p progress, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		targets := boardTargetsOf(v, p)
		// Beside the players the board fits the window's height, so a click needs no scrolling.
		var swap m.Attributes
		if action != "" {
			swap = htmx.Attrs{Target: "#board", Swap: htmx.OuterHTML}
		}
		var misses m.Component = m.Fragment()
		if action != "" {
			misses = m.For(missFields, func(f boardField) svg.Path {
				return svg.Path{
					D:     f.Path,
					Fill:  "transparent",
					Class: "cursor-pointer hover:fill-board-red/40",
					Ext:   htmx.Attrs{Post: action, Vals: fieldVals(f)},
				}
			})
		}
		var overlay m.Component = m.Fragment()
		if heat, ok := boardHeat(v, p); ok {
			// The playing area fades so the heatmap reads well; the darts of the visit stay on top.
			overlay = m.Fragment(
				svg.Path{D: dimPath(nil), Fill: "#000", FillOpacity: "0.6", PointerEvents: "none"},
				heatLayer(heat),
			)
		}
		return h.Div{
			Class: "mx-auto aspect-square w-full max-w-2xl rounded-full shadow-[0_1rem_2rem_rgba(0,0,0,0.6)] lg:max-w-[min(42rem,calc(100dvh-7rem))]",
		}.With(
			svg.SVG{ViewBox: boardViewBox, Class: "h-full w-full", Role: "img", Ext: swap, Aria: &h.Aria{Label: T(ctx).Dartboard()}}.With(
				svg.Circle{CX: "228", CY: "228", R: "226", Fill: "#0b0c0f", Stroke: "#2b2e35", StrokeWidth: "3"},
				misses,
				m.For(boardFields, func(f boardField) m.Component {
					var field m.Component
					if action != "" {
						// The hover color fills the field rather than outlining it: the fields
						// drawn later and the dim layer would cover part of an outline.
						field = svg.Path{
							D:           f.Path,
							Fill:        f.Fill,
							Stroke:      boardWire,
							StrokeWidth: "0.8",
							Class:       "cursor-pointer hover:fill-amber-400",
							Ext:         htmx.Attrs{Post: action, Vals: fieldVals(f)},
						}
					} else {
						field = svg.Path{D: f.Path, Fill: f.Fill, Stroke: boardWire, StrokeWidth: "0.8"}
					}
					return field
				}),
				m.If(len(targets) > 0, targetMarks(targets)),
				overlay,
				m.For(boardNumbers, func(n boardNumber) m.Component {
					var number m.Component
					if isBoardTarget(targets, n.Text) {
						number = svg.Text{
							X:                n.X,
							Y:                n.Y,
							Fill:             boardTarget,
							FontSize:         "32",
							FontFamily:       "ui-sans-serif, system-ui, sans-serif",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							PointerEvents:    "none",
							Text:             n.Text,
						}
					} else {
						number = svg.Text{
							X:                n.X,
							Y:                n.Y,
							Fill:             "#e9dcc0",
							FontSize:         "24",
							FontFamily:       "ui-sans-serif, system-ui, sans-serif",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							PointerEvents:    "none",
							Text:             n.Text,
						}
					}
					return number
				}),
				m.For(boardDarts(v, p), func(d boardDart) svg.G {
					return svg.G{Class: h.ClassIf(d.Faded, "opacity-40"), PointerEvents: "none"}.With(
						m.If(d.Latest, svg.Circle{CX: d.X, CY: d.Y, R: "9", Fill: d.Fill, Class: "svg-center animate-ping"}),
						svg.Circle{
							CX:          d.X,
							CY:          d.Y,
							R:           "9",
							Fill:        d.Fill,
							Stroke:      "#0b0c0f",
							StrokeWidth: "2.5",
							Class:       h.Classes("svg-center", h.ClassIf(d.Latest, "animate-dart-in")),
						},
						svg.Text{
							X:                d.X,
							Y:                d.Y,
							Fill:             "#0b0c0f",
							FontSize:         "13",
							FontWeight:       "800",
							TextAnchor:       "middle",
							DominantBaseline: "central",
							Text:             d.Label,
						},
					)
				}),
			),
		)
	})
}

// targetMarks highlights the fields to hit: the next one in around the clock or segment training, the open
// numbers in cricket. A colored layer on a field hardly showed on the cream fields
// (user, 2026-10-13), so the rest of the board is dimmed instead: the fields keep their
// own colors, with a bright outline. A single target's outline pulses; several pulsing
// at once would make the board restless.
func targetMarks(targets []boardGoal) m.Component {
	var highlight m.Component = m.Fragment()
	if len(targets) == 1 {
		var bullRing m.Component = m.Fragment()
		if targets[0].Number == dartboard.BullNumber {
			// The bull is small on the board: a ring around it makes it easy to spot. Only
			// as the single target: beside others (cricket) the ring would cut through the
			// inner singles of every number.
			bullRing = svg.Circle{CX: "228", CY: "228", R: "26", Fill: "none", Stroke: boardTarget, StrokeWidth: "4", PointerEvents: "none"}
		}
		// A wide soft edge that lights up and fades.
		var bullGlow m.Component = m.Fragment()
		if targets[0].Number == dartboard.BullNumber {
			bullGlow = svg.Circle{CX: "228", CY: "228", R: "26", Fill: "none", Stroke: boardTarget, StrokeWidth: "12", StrokeOpacity: "0.5"}
		}
		highlight = m.Fragment(
			bullRing,
			svg.G{Class: "animate-target", PointerEvents: "none"}.With(
				svg.Path{
					D:              targetPath(targets[0]),
					Fill:           "none",
					Stroke:         boardTarget,
					StrokeWidth:    "12",
					StrokeOpacity:  "0.5",
					StrokeLinejoin: "round",
				},
				bullGlow,
			),
		)
	}
	return m.Fragment(
		svg.Path{D: dimPath(targets), Fill: "#000", FillOpacity: "0.6", FillRule: "evenodd", PointerEvents: "none"},
		m.For(targets, func(target boardGoal) svg.Path {
			return svg.Path{D: targetPath(target), Fill: "none", Stroke: boardTarget, StrokeWidth: "4", StrokeLinejoin: "round", PointerEvents: "none"}
		}),
		highlight,
	)
}

// visitScoreView shows the score of the visit that just finished large over the board: it
// fades in and slowly out (visitScoreClasses), only when the board comes in with that dart
// new (effect-transient, see sounds.js). It sits in the board's column, which is relative,
// and takes no clicks. A dark outline around the letters (text-outline) keeps it legible on
// the cream fields; the label shrinks to the board's width (fitText).
func visitScoreView(t Texts, v service.GameView, p progress) m.Component {
	if score, ok := visitScore(t, v, p); ok {
		return h.Div{
			Class: "effect-transient @container pointer-events-none absolute inset-0 z-10 flex items-center justify-center px-4",
			Role:  "status",
		}.With(
			h.Div{
				Class: h.Classes("text-outline font-number font-extrabold uppercase leading-none", visitScoreClasses(score)),
			}.With(
				fitText(score.Value, "14rem"),
			),
		)
	}
	return m.Fragment()
}
