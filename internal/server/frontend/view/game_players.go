package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/cricket"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/turn"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

// playerCard shows the player whose turn it is (or the winner) in large: the main value
// (rest, target) and a second key figure next to it. With more than one leg or set to
// win, it shows those won as dots.
func playerCard(ctx context.Context, v service.GameView, p progress, l playerLine, keypad bool) m.Component {
	t := T(ctx)
	winner := p.isWinner(l.ID)
	accent := playerAccent(v, l.ID)
	var badge m.Component
	if winner {
		badge = h.Span{
			Class: "rounded-full bg-amber-400 px-3 py-0.5 font-display text-lg font-extrabold uppercase text-pub-950",
			Text:  t.Win(),
		}
	} else {
		badge = h.Span{
			Class: h.Classes(
				"rounded-full px-3 py-0.5 font-display text-lg font-extrabold uppercase text-board-cream",
				accent.Badge,
			),
			Text: t.ToThrow(),
		}
	}
	var stat m.Component = m.Fragment()
	if l.Stat != "" {
		stat = h.Div{Class: "text-right"}.With(
			h.Div{Class: "font-number text-3xl leading-none font-semibold tabular-nums text-white/90", Text: l.Stat},
			h.Div{Class: "mt-1 text-xs uppercase tracking-widest text-white/50", Text: l.StatCaption},
		)
	}
	var marks m.Component = m.Fragment()
	if st, ok := v.State.(cricket.State); ok {
		marks = cricketMarks(t, st, l.ID, false)
	}
	tiles := p.running() && !p.BullingOff && !winner
	var controls m.Component = m.Fragment()
	if tiles || v.CanThrow {
		// The darts of the visit, with the way to take the last dart back next to them.
		controls = h.Div{Class: "mt-4 flex items-center gap-2"}.With(
			h.Div{Class: "min-w-0 flex-1"}.With(m.If(tiles, dartTiles(v, p, keypad))),
			undoButton(t, v),
		)
	}
	return h.Div{
		Class: h.Classes(
			"relative rounded-3xl border p-5 transition-colors duration-300",
			h.ClassIf(!winner, "bg-gradient-to-br to-pub-900 animate-glow "+accent.Card),
			h.ClassIf(winner, "border-amber-400/80 bg-gradient-to-br from-amber-400/25 to-pub-900 [--glow-color:var(--color-amber-400)] animate-glow"),
		),
	}.With(
		h.Div{Class: "flex items-center justify-between gap-2"}.With(
			h.Span{Class: "truncate font-display text-2xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, l.ID)},
			playerBoardTag(v, l.ID),
			legDots(t, v, l),
			badge,
		),
		h.Div{Class: "mt-2 flex items-end justify-between gap-3"}.With(
			h.Div{}.With(
				h.Div{Class: "font-number text-6xl leading-none font-extrabold tabular-nums sm:text-7xl", Text: l.Value},
				h.Div{Class: "mt-1 text-xs uppercase tracking-widest text-white/50", Text: l.Caption},
			),
			stat,
		),
		marks,
		controls,
	)
}

// playerBoardTag shows the board a player throws on, in games where the players have
// boards of their own.
func playerBoardTag(v service.GameView, id int64) m.Component {
	if name := playerBoardName(v, id); name != "" {
		return h.Span{Class: "shrink-0 rounded-full bg-white/10 px-2 py-0.5 text-xs text-white/60", Text: "📷 " + name}
	}
	return m.Fragment()
}

// playerRow shows a player who waits, in one compact line; next marks who throws next.
func playerRow(ctx context.Context, v service.GameView, p progress, l playerLine, next bool) m.Component {
	texts := T(ctx)
	var badge m.Component = m.Fragment()
	if l.Left {
		badge = h.Div{Class: "text-xs font-semibold uppercase tracking-widest text-white/40", Text: texts.PlayerLeft()}
	} else if next {
		badge = h.Div{Class: "text-xs font-semibold uppercase tracking-widest text-emerald-300/80", Text: texts.Next()}
	}
	var marks m.Component = m.Fragment()
	if st, ok := v.State.(cricket.State); ok {
		marks = cricketMarks(texts, st, l.ID, true)
	}
	// The player's last turn, as part of their tile.
	var lastVisit m.Component = m.Fragment()
	if t, ok := lastTurnOf(texts, v, l.ID); ok {
		lastVisit = h.Div{Class: "mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm"}.With(
			turnDartsList(texts, v, t.Darts, true),
			m.If(t.Value != "", h.Span{
				Class: h.Classes(
					"text-white/60",
					h.ClassIf(t.Bust, "rounded-full bg-board-red/25 px-2 py-0.5 text-xs font-semibold text-red-300"),
					h.ClassIf(t.Strong, "font-number text-lg font-extrabold text-amber-300"),
				),
				Text: t.Value,
			}),
		)
	}
	var stat m.Component = m.Fragment()
	if l.Stat != "" {
		stat = h.Div{Class: "text-right lg:max-xl:hidden"}.With(
			h.Div{Class: "font-number text-xl leading-none font-semibold tabular-nums text-white/70", Text: l.Stat},
			h.Div{Class: "text-[0.65rem] uppercase tracking-widest text-white/40", Text: l.StatCaption},
		)
	}
	return h.Div{
		Class: h.Classes(
			"flex items-center gap-3 rounded-2xl border border-white/10 bg-pub-900/70 px-4 py-2",
			h.ClassIf(!next && p.running() && !l.Left, "opacity-60"),
			h.ClassIf(l.Left, "opacity-40"),
		),
	}.With(
		h.Div{Class: "min-w-0 flex-1"}.With(
			h.Div{Class: "flex items-center gap-2"}.With(
				h.Span{Class: "truncate font-display text-xl font-semibold uppercase tracking-wide", Text: playerName(ctx, v, l.ID)},
				playerBoardTag(v, l.ID),
				legDots(texts, v, l),
			),
			badge,
			marks,
			lastVisit,
		),
		stat,
		h.Div{Class: "w-20 text-right"}.With(
			h.Div{Class: "font-number text-4xl leading-none font-extrabold tabular-nums", Text: l.Value},
			h.Div{Class: "text-[0.65rem] uppercase tracking-widest text-white/40", Text: l.Caption},
		),
	)
}

// legDots shows the sets a player won (sky squares) and the legs of the current set
// (amber dots), each with more than one to win.
func legDots(t Texts, v service.GameView, l playerLine) m.Component {
	var sets m.Component = m.Fragment()
	if v.Game.Sets > 1 {
		var setDots []m.Component
		for i := range v.Game.Sets {
			setDots = append(setDots, h.Span{
				Class: h.Classes(
					"size-3 rounded-sm",
					h.ClassIf(i < l.Sets, "bg-sky-400 shadow shadow-sky-400/60"),
					h.ClassIf(i >= l.Sets, "bg-white/15"),
				),
			})
		}
		sets = h.Span{Class: "flex gap-1", Title: t.SetsWon(l.Sets)}.With(setDots...)
	}
	var legs m.Component = m.Fragment()
	if v.Game.Legs > 1 {
		var legDots []m.Component
		for i := range v.Game.Legs {
			legDots = append(legDots, h.Span{
				Class: h.Classes(
					"size-3 rounded-full",
					h.ClassIf(i < l.Legs, "bg-amber-400 shadow shadow-amber-400/60"),
					h.ClassIf(i >= l.Legs, "bg-white/15"),
				),
			})
		}
		legs = h.Span{Class: "flex gap-1", Title: t.LegsWon(l.Legs)}.With(legDots...)
	}
	return m.Fragment(
		sets,
		legs,
	)
}

// cricketMarks is a player's row of the scoreboard: the marks on each number as the usual
// symbols. A number every player has closed is dead and greyed out; compact is for the
// tiles of the waiting players.
func cricketMarks(t Texts, st cricket.State, id int64, compact bool) m.Component {
	ps, _ := st.Player(id)
	var marksByNumber []m.Component
	for k, n := range st.Targets {
		closed := ps.Marks[k] >= cricket.MarksToClose
		marksByNumber = append(marksByNumber, h.Div{
			Class: h.Classes(
				"rounded-lg",
				h.ClassIf(!compact, "py-1"),
				h.ClassIf(st.Dead(k), "opacity-30"),
				h.ClassIf(closed, "bg-board-green/25 text-emerald-300"),
				h.ClassIf(!closed, "bg-white/5"),
			),
		}.With(
			h.Div{
				Class: h.Classes(
					"truncate font-semibold uppercase tracking-wider text-white/50",
					h.ClassIf(!compact, "text-xs"),
					h.ClassIf(compact, "text-[0.6rem]"),
				),
				Text: targetLabel(t, n),
			},
			h.Div{
				Role:  "img",
				Class: h.Classes("flex items-center justify-center", h.ClassIf(!compact, "h-8"), h.ClassIf(compact, "h-6")),
				Aria:  &h.Aria{Label: t.NMarks(ps.Marks[k])},
			}.With(
				h.Span{Class: h.Classes(h.ClassIf(!compact, "size-8"), h.ClassIf(compact, "size-6"))}.With(
					cricketMark(ps.Marks[k]),
				),
			),
		))
	}
	return h.Div{
		Class: h.Classes(
			"grid gap-1 text-center",
			h.ClassIf(len(st.Targets) == 7, "grid-cols-7"),
			h.ClassIf(len(st.Targets) != 7, "grid-cols-6"),
			h.ClassIf(!compact, "mt-3"),
			h.ClassIf(compact, "mt-1"),
		),
	}.With(
		m.Fragment(marksByNumber...),
	)
}

// cricketMark draws the marks on a cricket number as lines of exact angles: a slash at
// 45 degrees for one mark, an X (the strokes at 90 degrees to each other) for two, and
// the X in a circle for a closed number. It fills its parent and takes the text's color.
func cricketMark(marks int) m.Component {
	if marks > 0 {
		return svg.SVG{
			ViewBox:       "0 0 24 24",
			Class:         "size-full",
			Fill:          "none",
			Stroke:        "currentColor",
			StrokeWidth:   "2.5",
			StrokeLinecap: "round",
			Aria:          &h.Aria{Hidden: "true"},
		}.With(
			svg.Line{X1: "7", Y1: "17", X2: "17", Y2: "7"},
			m.If(marks >= 2, svg.Line{X1: "7", Y1: "7", X2: "17", Y2: "17"}),
			m.If(marks >= cricket.MarksToClose, svg.Circle{CX: "12", CY: "12", R: "10"}),
		)
	}
	return m.Fragment()
}

// dartTiles shows the three darts of the visit, with the way to finish where darts are
// still to come. The next free place is a button for a dart the cameras missed.
func dartTiles(v service.GameView, p progress, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		thrown, suggestion := turnDarts(v, p), checkoutSuggestion(v, p)
		addable := mayAddDart(v, p) && !keypad && !p.WaitingForTakeout
		waiting := p.running() && !p.WaitingForTakeout && p.CurrentPlayerID != nil
		var tiles []m.Component
		for i := range turn.DartsPerTurn {
			next := waiting && i == len(thrown)
			var tile m.Component
			if i < len(thrown) {
				tile = dartTile(t, v, thrown[i])
			} else if j := i - len(thrown); j < len(suggestion) {
				// The way to finish, like Autodarts shows it.
				tile = freeSlot(t, v, addable && j == 0, next, freeSlotClasses(next, true), t.CheckoutSuggestion(),
					fitText(dartLabel(t, suggestion[j]), "1.75rem"),
					m.If(j == 0, h.Span{Class: "text-[0.6rem] font-semibold uppercase tracking-widest text-amber-300/60", Text: t.Checkout()}),
				)
			} else {
				tile = freeSlot(t, v, addable && j == 0, next, freeSlotClasses(next, false), "", h.Text(strconv.Itoa(i+1)))
			}
			tiles = append(tiles, tile)
		}
		return h.Div{Class: "grid grid-cols-3 gap-2"}.With(tiles...)
	})
}

// dartTile shows a dart of the current turn in large; players who may enter darts can tap it to correct it.
// The dart just thrown flies in.
func dartTile(t Texts, v service.GameView, d throw.Dart) m.Component {
	if mayEditDart(v, d) {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(dartTileClasses(v, d), "hover:brightness-110 active:scale-95"),
			Title: t.Correct(),
			Ext:   htmx.Attrs{Get: dartEditURL(v, d), Target: "#board", Swap: htmx.OuterHTML},
		}.With(
			fitText(gameDartLabel(t, v, d), "2.25rem"),
		)
	} else {
		return h.Span{Class: dartTileClasses(v, d)}.With(fitText(gameDartLabel(t, v, d), "2.25rem"))
	}
}

// freeSlot is a place of the visit that has no dart yet; with add it is the button that
// shows the keypad for a dart the cameras missed.
func freeSlot(t Texts, v service.GameView, add, next bool, classes, title string, children ...m.Component) m.Component {
	children = append(children, nextDartBorder(next))
	if add {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(classes, "cursor-pointer transition hover:border-white/50 hover:text-white/50"),
			Title: t.EnterDart(),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/keypad"), Target: "#board", Swap: htmx.OuterHTML},
		}.With(children...)
	} else {
		return h.Span{Class: classes, Title: title}.With(children...)
	}
}

func nextDartBorder(next bool) m.Component {
	if next {
		return svg.SVG{
			Class: "dart-border pointer-events-none absolute inset-0 size-full overflow-visible",
			Aria:  &h.Aria{Hidden: "true"},
		}.With(
			svg.Rect{Width: "100%", Height: "100%", RX: "10", Fill: "none", Stroke: "currentColor", StrokeWidth: "2", StrokeDasharray: "6 6"},
		)
	}
	return m.Fragment()
}

// fitText is a label that shrinks to fit the width of its container (an element with
// @container): the largest size is size, long labels like DANEBEN or BULLSEYE get
// smaller, whatever the font and the screen.
func fitText(label, size string) m.Component {
	return h.Span{Class: "text-fit", Style: fitStyle(label, size), Text: label}
}
