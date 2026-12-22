package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

// inputPanel is what goes with entering darts below the players: the dart being corrected,
// or the bull-off. The keys are on the board or the keypad beside it (keypadPanel).
func inputPanel(v service.GameView, p progress, editing *throw.Dart, keypad bool) m.Component {
	if correcting(v, editing) {
		return editPanel(v, *editing)
	} else if p.BullingOff && p.running() {
		return bullOffPanel(v, p, keypad)
	}
	return m.Fragment()
}

// keypadPanel is the keypad in place of the board (keypadShown): to correct a dart, the
// buttons of the bull-off, or the input of the next dart.
func keypadPanel(v service.GameView, p progress, editing *throw.Dart, adding bool) m.Component {
	if correcting(v, editing) {
		return keypad(v, dartEditURL(v, *editing))
	} else {
		var keys m.Component
		if p.BullingOff {
			keys = bullOffKeys(v)
		} else {
			keys = dartInput(v, gameURL(v.Game.ID, "/darts"))
		}
		return m.Fragment(
			m.If(adding && !handEntry(v, p), hideKeypadButton(v)),
			botLock(v, p, keys),
		)
	}
}

// inputToggle switches between the board and the keypad on this device (a cookie, see
// controller.chooseInput), as a chip in the heading, so the board keeps all of the right
// side. It is a form of its own: the page loads again, so its live updates come with the
// new choice too.
func inputToggle(v service.GameView, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		value, label := "keypad", "⌨ "+t.ShowKeypad()
		if keypad {
			value, label = "board", "◎ "+t.ShowDartboard()
		}
		return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/input")}.With(
			h.Button{Type: h.ButtonSubmit, Name: "input", Value: &value, Class: inputToggleClass, Text: label},
		)
	})
}

// botLock shows the input of darts locked while a bot is up, so the page keeps its layout
// (see handEntry) but nobody enters the bot's darts: the server throws them.
func botLock(v service.GameView, p progress, content m.Component) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		if botUp(v, p) {
			return h.Fieldset{Disabled: true, Class: "opacity-40", Title: t.BotThrows()}.With(
				h.Legend{Class: "sr-only", Text: t.BotThrows()},
				content,
			)
		} else {
			return content
		}
	})
}

// turnControls are below the current player's card: what to do when the darts are to be
// pulled out.
func turnControls(ctx context.Context, v service.GameView, p progress) m.Component {
	t := T(ctx)
	var takeout m.Component = m.Fragment()
	if p.WaitingForTakeout {
		var label m.Component
		if p.SetOver {
			label = h.Span{Class: "block text-white/70", Text: t.ThenSet(p.Set + 1)}
		} else if p.LegOver {
			label = h.Span{Class: "block text-white/70", Text: t.ThenLeg(p.Leg + 1)}
		} else {
			label = h.Span{Class: "block text-white/70", Text: t.ThenPlayer(nextPlayerName(ctx, v, p))}
		}
		takeout = h.Div{
			Class: "flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-amber-400/50 bg-amber-400/10 px-4 py-3 [--glow-color:var(--color-amber-400)] animate-glow",
			Role:  "status",
		}.With(
			h.Span{}.With(
				h.Span{Class: "font-display text-2xl font-extrabold uppercase text-amber-300", Text: t.PullDarts()},
				label,
				m.If(v.HasBoard(), h.Span{Class: "block text-sm text-white/50", Text: t.CameraSeesTakeout()}),
			),
			m.If(v.CanThrow, h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-xl bg-amber-400 px-5 py-3 font-display text-xl font-extrabold uppercase text-pub-950 transition hover:bg-amber-300 active:scale-95",
				Ext:   htmx.Attrs{Post: gameURL(v.Game.ID, "/takeout"), Target: "#board", Swap: htmx.OuterHTML},
				Text:  t.DartsPulled(),
			}),
		)
	}
	elapsed, total, timed := turnClock(v, p)
	var timer m.Component = m.Fragment()
	if timed {
		timer = h.Div{
			Class: "h-1.5 overflow-hidden rounded-full bg-white/10",
			Role:  "timer",
			Aria:  &h.Aria{Label: t.TurnTimeLeft()},
		}.With(
			h.Div{Class: "h-full origin-left rounded-full bg-amber-400 animate-turn", Style: turnClockStyle(elapsed, total)},
		)
	}
	return m.Fragment(
		takeout,
		timer,
	)
}

// undoButton takes the last dart back, as a small button next to the darts of the visit.
func undoButton(t Texts, v service.GameView) m.Component {
	if !v.CanThrow {
		return m.Fragment()
	}
	return h.Button{
		Type:     h.ButtonButton,
		Class:    "flex h-14 w-12 shrink-0 items-center justify-center rounded-xl border border-white/15 text-2xl text-white/70 transition hover:bg-white/10 active:scale-95 disabled:opacity-30 sm:h-16",
		Title:    t.UndoLastDart(),
		Disabled: !v.MayUndo(),
		Aria:     &h.Aria{Label: t.UndoLastDart()},
		Ext:      htmx.Attrs{Post: gameURL(v.Game.ID, "/undo"), Target: "#board", Swap: htmx.OuterHTML},
		Text:     "↶",
	}
}

// keypad enters a dart (posted to action): choose single, double or triple, then tap the
// number. The keys follow the chosen multiplier with CSS only: D1…D20 and Bullseye for
// double, T1…T20 for triple, where the bull is greyed out (there is no triple bull).
func keypad(v service.GameView, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		target := currentTarget(v).Number
		var singles m.Component
		if v.Game.Mode == game.ModeSegmentTraining {
			singles = m.Fragment(
				segmentButton(dartboard.Inner, t.Inner(), true),
				segmentButton(dartboard.Outer, t.Outer(), false),
			)
		} else {
			singles = segmentButton(dartboard.Single, t.Single(), true)
		}
		var numbers []m.Component
		for n := 1; n <= 20; n++ {
			numbers = append(numbers, h.Button{
				Type:  h.ButtonSubmit,
				Name:  "number",
				Value: new(strconv.Itoa(n)),
				Class: h.Classes(
					"h-14 rounded-xl font-number text-3xl font-semibold transition active:scale-90 sm:h-16 lg:h-12",
					h.ClassIf(uint8(n) == target, "bg-board-green text-board-cream shadow-lg shadow-board-green/40 hover:brightness-110"),
					h.ClassIf(uint8(n) != target, "bg-pub-700 text-board-cream hover:bg-pub-700/70"),
				),
			}.With(
				h.Span{Class: "hidden text-xl group-has-[[value='double']:checked]/keypad:inline", Text: "D"},
				h.Span{Class: "hidden text-xl group-has-[[value='triple']:checked]/keypad:inline", Text: "T"},
				h.Text(strconv.Itoa(n)),
			))
		}
		return h.Form{Class: "group/keypad flex flex-col gap-3", Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
			h.Div{
				Class: h.Classes(
					"grid gap-1 rounded-2xl bg-pub-800 p-1",
					h.ClassIf(v.Game.Mode == game.ModeSegmentTraining, "grid-cols-4"),
					h.ClassIf(v.Game.Mode != game.ModeSegmentTraining, "grid-cols-3"),
				),
				Role: "group",
				Aria: &h.Aria{Label: t.Multiplier()},
			}.With(
				singles,
				segmentButton(dartboard.Double, t.Double(), false),
				segmentButton(dartboard.Triple, t.Triple(), false),
			),
			h.Div{Class: "grid grid-cols-5 gap-2"}.With(
				m.Fragment(numbers...),
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "number",
					Value: new("25"),
					Class: h.Classes(
						"@container col-span-2 h-14 rounded-xl px-2 font-number font-extrabold uppercase text-board-cream transition active:scale-95 sm:h-16 lg:h-12",
						h.ClassIf(target == dartboard.BullNumber, "bg-board-green shadow-lg shadow-board-green/40 ring-2 ring-white"),
						h.ClassIf(target != dartboard.BullNumber, "bg-board-green/80 hover:bg-board-green"),
						"group-has-[[value='triple']:checked]/keypad:pointer-events-none group-has-[[value='triple']:checked]/keypad:opacity-30",
					),
				}.With(
					h.Span{Class: "group-has-[[value='double']:checked]/keypad:hidden"}.With(
						fitText(t.Bull(), "1.875rem"),
					),
					h.Span{Class: "hidden group-has-[[value='double']:checked]/keypad:inline"}.With(
						fitText(t.Bullseye(), "1.875rem"),
					),
				),
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "miss",
					Value: new("true"),
					Class: "@container col-span-3 h-14 rounded-xl bg-board-red/85 px-2 font-number font-extrabold uppercase text-board-cream transition hover:bg-board-red active:scale-95 sm:h-16 lg:h-12",
				}.With(
					fitText(t.Miss(), "1.875rem"),
				),
			),
		)
	})
}

// dartInput enters the next dart. In segment training only hitting the target or not
// matters, so there are buttons for that; the full keypad is folded away for the rare
// case someone wants to enter the exact number.
func dartInput(v service.GameView, action string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		goal := currentTarget(v)
		target := goal.Number
		if target == 0 {
			return keypad(v, action)
		} else {
			multipliers := multiplierButtons(v.Game.Rules, goal)
			hitLabel := t.Hit()
			if isShanghai(v.Game.Rules) {
				hitLabel = "S" + targetLabel(t, target)
			}
			var multiplierKeys m.Component = m.Fragment()
			if multipliers {
				multiplierKeys = m.Fragment(
					quickDart(action, target, dartboard.Double, "D"+targetLabel(t, target), false, "1.875rem", "h-16 bg-board-green/75 shadow-board-green/30"),
					quickDart(action, target, dartboard.Triple, "T"+targetLabel(t, target), false, "1.875rem", "h-16 bg-board-green/75 shadow-board-green/30"),
				)
			}
			var missLabel m.Component
			if multipliers {
				missLabel = fitText(t.Miss(), "1.875rem")
			} else {
				missLabel = fitText(t.Miss(), "3rem")
			}
			var hint m.Component = m.Fragment()
			if rules, ok := v.Game.Rules.(*segmenttraining.Settings); ok && rules.MultiplierSkips {
				message := t.TrainingSkips()
				if rules.FinishSequence && rules.Bull {
					message += " " + t.TrainingBullFinish()
				}
				hint = h.P{Class: hintClass, Text: message}
			}
			return h.Div{Class: "flex flex-col gap-3"}.With(
				h.Div{
					Class: h.Classes("grid gap-2", h.ClassIf(!multipliers, "grid-cols-2"), h.ClassIf(multipliers, "grid-cols-3")),
				}.With(
					quickDart(action, target, goal.Aim().Segment, hitLabel, multipliers, "3rem", "h-24 bg-board-green shadow-board-green/40"),
					multiplierKeys,
					h.Form{Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
						h.Button{
							Type:  h.ButtonSubmit,
							Name:  "miss",
							Value: new("true"),
							Class: h.Classes(
								"@container w-full rounded-2xl bg-board-red/85 px-2 font-number font-extrabold uppercase text-board-cream shadow-lg shadow-board-red/30 transition hover:bg-board-red active:scale-95",
								h.ClassIf(!multipliers, "h-24"),
								h.ClassIf(multipliers, "h-16"),
							),
						}.With(
							missLabel,
						),
					),
				),
				hint,
				h.Details{Class: "group"}.With(
					h.Summary{Class: "cursor-pointer list-none text-sm font-semibold text-white/50 hover:text-white/80"}.With(
						h.Span{Class: "group-open:hidden", Text: "▸ " + t.OtherNumber()},
						h.Span{Class: "hidden group-open:inline", Text: "▾ " + t.OtherNumber()},
					),
					h.Div{Class: "mt-3"}.With(keypad(v, action)),
				),
			)
		}
	})
}

// quickDart is a button that enters a given field; wide spans the whole row, size is the
// label's largest size (see fitText).
func quickDart(action string, number uint8, segment dartboard.Segment, label string, wide bool, size, classes string) m.Component {
	return h.Form{Class: h.ClassIf(wide, "col-span-3"), Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
		h.Input{Type: h.InputHidden, Name: "number", Value: new(strconv.Itoa(int(number)))},
		h.Input{Type: h.InputHidden, Name: "segment", Value: new(segment.String())},
		h.Button{
			Type: h.ButtonSubmit,
			Class: h.Classes(
				"@container w-full rounded-2xl px-2 font-number font-extrabold uppercase text-board-cream shadow-lg transition hover:brightness-110 active:scale-95",
				classes,
			),
		}.With(
			fitText(label, size),
		),
	)
}

// segmentButton is one option of the single/double/triple control. On the bull key,
// single is the bull and double the bullseye (see controller.dartFromForm).
func segmentButton(segment dartboard.Segment, label string, checked bool) m.Component {
	return h.Label{Class: "cursor-pointer"}.With(
		h.Input{Type: h.InputRadio, Name: "segment", Value: new(segment.String()), Checked: checked, Class: "peer sr-only"},
		h.Span{
			Class: "block rounded-xl py-2 text-center font-display text-xl font-semibold uppercase tracking-wide text-white/60 transition peer-checked:bg-board-cream peer-checked:text-pub-950 peer-checked:shadow peer-focus-visible:ring-2 peer-focus-visible:ring-amber-400",
			Text:  label,
		},
	)
}

// addDartButton shows the keypad for a dart the cameras missed, where there is no free
// place to click.
func addDartButton(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(btnSecondary, btnSmall),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/keypad"), Target: "#board", Swap: htmx.OuterHTML},
			Text:  T(ctx).EnterDart(),
		}
	})
}

// hideKeypadButton closes the keypad that was opened for a dart the cameras missed.
func hideKeypadButton(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return h.Button{
			Type:  h.ButtonButton,
			Class: h.Classes(btnSecondary, btnSmall),
			Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/board"), Target: "#board", Swap: htmx.OuterHTML},
			Text:  T(ctx).HideKeypad(),
		}
	})
}

// editPanel shows the dart being corrected, with the board or the keypad beside it.
func editPanel(v service.GameView, d throw.Dart) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return h.Div{
			Class: "flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3",
		}.With(
			h.Span{}.With(
				h.Span{Class: "font-display text-xl font-extrabold uppercase text-sky-300", Text: t.CorrectDart()},
				h.Text(" "+t.DartBy(gameDartLabel(t, v, d), dartThrower(ctx, v, d.ID))),
				h.Span{Class: "block text-sm text-white/60", Text: t.CorrectHint()},
			),
			h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-xl border border-white/20 px-4 py-2 text-sm font-semibold hover:bg-white/10",
				Ext:   htmx.Attrs{Get: gameURL(v.Game.ID, "/board"), Target: "#board", Swap: htmx.OuterHTML},
				Text:  t.Cancel(),
			},
		)
	})
}

// bullOffPanel shows the bull-off: who throws, the darts so far and, for entering them by
// hand, what counts (the bullseye beats the bull, which beats the rest). The cameras
// enter the darts with their position, so the closest wins.
func bullOffPanel(v service.GameView, p progress, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var history m.Component = m.Fragment()
		if darts := p.BullOff; len(darts) > 0 {
			var entries []m.Component
			for i, b := range darts {
				if b.Round > 0 && (i == 0 || darts[i-1].Round != b.Round) {
					entries = append(entries, h.Li{Class: "pt-1 text-xs font-semibold uppercase tracking-widest text-white/50", Text: t.BullOffAgain()})
				}
				entries = append(entries,
					h.Li{Class: "flex items-center justify-between gap-2"}.With(
						h.Span{Class: "font-semibold", Text: playerName(ctx, v, b.PlayerID)},
						h.Span{Class: "flex items-center gap-2"}.With(
							h.Span{Class: "text-sm text-white/50", Text: bullOffDistance(t, v.Darts[b.Entry])},
							dartLink(t, v, v.Darts[b.Entry]),
						),
					),
				)
			}
			history = h.Ul{Class: "mt-3 flex flex-col gap-1"}.With(entries...)
		}
		var decision m.Component = m.Fragment()
		if tie := p.BullOffTie; len(tie) > 0 && v.CanThrow {
			var buttons []m.Component
			for _, id := range tie {
				buttons = append(buttons, h.Button{
					Type:  h.ButtonButton,
					Class: btnAccent,
					Ext:   htmx.Attrs{Post: gameURL(v.Game.ID, "/bull-off/"+strconv.FormatInt(id, 10)), Target: "#board", Swap: htmx.OuterHTML},
					Text:  t.WasCloser(playerName(ctx, v, id)),
				},
				)
			}
			decision = h.Div{Class: "rounded-2xl border border-amber-400/50 bg-amber-400/10 px-4 py-3"}.With(
				h.Div{Class: "font-semibold text-amber-200", Text: t.BullOffTie()},
				h.Div{Class: "mt-2 flex flex-wrap gap-2"}.With(buttons...),
			)
		}
		return m.Fragment(
			h.Div{Class: "rounded-2xl border border-board-red/50 bg-board-red/10 px-4 py-3"}.With(
				h.Div{Class: "font-display text-2xl font-extrabold uppercase text-red-300", Text: t.BullOff()},
				h.Div{Class: "text-white/70", Text: t.BullOffRule(playerName(ctx, v, *p.CurrentPlayerID))},
				history,
			),
			decision,
			m.If(mayAddDart(v, p) && !keypad, addDartButton(v)),
		)
	})
}

// bullOffKeys are the keypad of the bull-off: only the bullseye, the bull and a miss
// matter there. On the board every field can be clicked; all but these two count alike.
func bullOffKeys(v service.GameView) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		action := gameURL(v.Game.ID, "/darts")
		return h.Div{Class: "grid grid-cols-3 gap-2"}.With(
			quickDart(action, dartboard.BullNumber, dartboard.Bullseye, t.Bullseye(), false, "1.875rem", "h-20 bg-board-red shadow-board-red/40"),
			quickDart(action, dartboard.BullNumber, dartboard.Bull, t.Bull(), false, "1.875rem", "h-20 bg-board-green shadow-board-green/40"),
			h.Form{Ext: htmx.Attrs{Post: action, Target: "#board", Swap: htmx.OuterHTML}}.With(
				h.Button{
					Type:  h.ButtonSubmit,
					Name:  "miss",
					Value: new("true"),
					Class: "@container h-20 w-full rounded-2xl bg-pub-700 px-2 font-number font-extrabold uppercase text-white/80 shadow-lg transition hover:bg-pub-700/70 active:scale-95",
				}.With(
					fitText(t.Miss(), "1.875rem"),
				),
			),
		)
	})
}
