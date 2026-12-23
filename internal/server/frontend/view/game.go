package view

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/sj14/darts-o-mat/internal/server/caller"
	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	"github.com/sj14/darts-o-mat/internal/server/domain/throw"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

func Game(user string, v service.GameView, errMsg string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		var ids []string
		for _, voice := range caller.Voices(ctx) {
			ids = append(ids, voice.ID)
		}
		// The server pushes the board whenever the game changes (darts from the cameras or
		// other devices, answered invitations); the board element swaps itself on "board".
		// After a lost connection connection.js fetches the board again (data-refresh).
		return pageLayout(ctx, modeLabel(T(ctx), v.Game.Settings), user, h.Div{
			Data: h.Data{"refresh": "#board"},
			Ext: m.Attrs(
				htmx.Attrs{Ext: "sse"},
				htmx.SSE{Connect: gameURL(v.Game.ID, "/events")},
			),
		}.With(
			m.If(len(ids) > 0, h.Script{Src: "/static/caller-settings.js", Defer: true, Data: h.Data{"voices": strings.Join(ids, " ")}}),
			Board(v, errMsg),
		))
	})
}

// Board is the part of the game page that htmx replaces after every dart.
// Until the game starts, it shows the lobby instead.
func Board(v service.GameView, errMsg string) m.Component {
	if !v.Started && !v.Game.Aborted() {
		return lobby(v, errMsg)
	} else {
		return scores(v, errMsg, nil, false, historyPageSize)
	}
}

// BoardEditing is the board with the keypad correcting an earlier dart.
func BoardEditing(v service.GameView, errMsg string, dart throw.Dart) m.Component {
	return scores(v, errMsg, &dart, false, historyPageSize)
}

// BoardAdding is the board with the keypad to enter a dart the cameras missed.
func BoardAdding(v service.GameView, errMsg string) m.Component {
	return scores(v, errMsg, nil, true, historyPageSize)
}

// gameTitle is the heading of the game with what belongs to it right now: the board, the
// way out, the round, set and leg, and with chooseInput the switch between the board and
// the keypad (keypad: the one shown). On the game page it is the head of the left column
// rather than a bar across the page: that column has room in height, while the board
// beside it takes all of the right side, from the top.
func gameTitle(v service.GameView, p *progress, chooseInput, keypad bool) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var trainingHint m.Component = m.Fragment()
		if rules, ok := v.Game.Rules.(*segmenttraining.Settings); ok && p == nil {
			trainingHint = h.P{Class: "mt-1 text-sm text-white/60", Text: trainingDetails(t, rules)}
		}
		var goalText m.Component = m.Fragment()
		if goal := modeGoal(t, v.Game.Settings); goal != "" {
			goalText = h.P{
				Class: "font-display text-xl font-semibold uppercase tracking-wider text-white/50 sm:text-2xl lg:text-xl",
				Text:  goal,
			}
		}
		// Who can still throw changes the board in a menu; for anyone else the board is
		// only shown while it is played on, not in a game that is over.
		var boardInfo m.Component = m.Fragment()
		if p != nil && p.running() && v.CanThrow && len(v.Boards) > 0 {
			boardInfo = boardMenu(t, v)
		} else if name := sharedBoardName(v); name != "" && (p == nil || p.running()) {
			boardInfo = h.Span{Class: "rounded-full bg-white/10 px-3 py-1", Text: "📷 " + name}
		}
		var leave m.Component = m.Fragment()
		if p != nil && v.CanThrow && p.running() {
			leave = leaveButton(t, v)
		}
		var roundInfo m.Component = m.Fragment()
		if p != nil && p.BullingOff && p.running() {
			roundInfo = h.Span{
				Class: "rounded-full bg-board-red/25 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-red-300",
				Text:  t.BullOff(),
			}
		} else if p != nil && p.running() {
			roundInfo = m.Fragment(
				h.Span{
					Class: "rounded-full bg-white/10 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider",
					Text:  roundLabel(t, p.Round, gameRoundLimit(v.Game)),
				},
				m.If(v.Game.Sets > 1, h.Span{
					Class: "rounded-full bg-sky-400/20 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-sky-300",
					Text:  t.SetN(p.Set),
				}),
				m.If(v.Game.Legs > 1, h.Span{
					Class: "rounded-full bg-amber-400/20 px-3 py-1 font-display text-base font-semibold uppercase tracking-wider text-amber-300",
					Text:  t.LegN(p.Leg),
				}),
			)
		}
		var tournamentLink m.Component = m.Fragment()
		if v.Game.TournamentID != nil {
			tournamentLink = h.A{
				Href:  tournamentURL(*v.Game.TournamentID, ""),
				Class: "rounded-full bg-amber-400/20 px-3 py-1 font-semibold text-amber-300 hover:bg-amber-400/30",
				Text:  "🏆 " + t.ToTournament(),
			}
		}
		return h.Div{Class: "mb-3 flex flex-col gap-3"}.With(
			h.Div{}.With(
				h.H1{
					Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl lg:text-4xl xl:text-5xl",
					Text:  modeName(t, v.Game.Settings),
				},
				trainingHint,
				goalText,
			),
			h.Div{Class: "flex flex-wrap items-center gap-2 text-sm text-white/60"}.With(
				boardInfo,
				leave,
				roundInfo,
				tournamentLink,
				m.If(chooseInput, inputToggle(v, keypad)),
			),
		)
	})
}

// boardMenu is the board the viewer's players throw on, with a menu to change it or to take
// them off it, e.g. when it broke: then the keypad takes over, as if they had played
// without a board from the start. A <details> opens it without JavaScript; choosing swaps
// the page's board, which closes it.
func boardMenu(t Texts, v service.GameView) m.Component {
	current, name, on := myBoard(v)
	if !on {
		name = t.NoBoard()
	}
	var choices []m.Component
	for _, b := range v.Boards {
		var confirm string
		if b.InUse {
			confirm = t.BoardInUseConfirm()
		}
		selected := on && b.ID == current
		choices = append(choices, h.Button{
			Type:     h.ButtonButton,
			Class:    "flex flex-col rounded-lg px-3 py-2 text-left hover:bg-white/10 disabled:cursor-default disabled:opacity-60 disabled:hover:bg-transparent",
			Title:    t.PlayOnBoard(),
			Disabled: selected,
			Ext:      htmx.Attrs{Post: gameURL(v.Game.ID, "/board"), Vals: boardVals(b.ID), Target: "#board", Swap: htmx.OuterHTML, Confirm: confirm},
		}.With(
			h.Span{Class: "font-semibold"}.With(
				h.Text("📷 "+b.Name),
				m.If(selected, h.Text("✓")),
			),
			m.If(b.InUse, h.Span{Class: "text-xs text-white/50", Text: t.BoardInUse()}),
		))
	}
	return h.Details{Class: "relative"}.With(
		h.Summary{
			Class: "cursor-pointer list-none rounded-full border border-white/20 bg-white/10 px-3 py-1 hover:bg-white/15 [&::-webkit-details-marker]:hidden",
			Title: t.Board(),
		}.With(
			h.Text("📷 "+name),
			h.Span{Class: "text-white/40", Text: "▾"},
		),
		h.Div{
			Class: "absolute left-0 z-20 mt-1 flex min-w-56 flex-col rounded-xl border border-white/15 bg-pub-900 p-1 shadow-xl shadow-black/40",
		}.With(
			m.Fragment(choices...),
			m.If(on, h.Button{
				Type:  h.ButtonButton,
				Class: "rounded-lg border-t border-white/10 px-3 py-2 text-left text-red-300 hover:bg-board-red/20",
				Ext: htmx.Attrs{
					Post:    gameURL(v.Game.ID, "/board"),
					Vals:    `{"board_id": ""}`,
					Target:  "#board",
					Swap:    htmx.OuterHTML,
					Confirm: t.RemoveBoardConfirm(),
				},
				Text: t.RemoveBoard(),
			}),
		),
	)
}

// QuickMatchCheck asks after the delay whether an older waiting quick match fits by now
// (POST /games/{id}/quick): the page goes there if the player was moved, else the answer
// is this again with the delay until the next one will fit, or nothing if none will.
func QuickMatchCheck(gameID int64, after time.Duration) m.Component {
	return h.Div{
		Ext: htmx.Attrs{
			Post:    gameURL(gameID, "/quick"),
			Trigger: "load delay:" + strconv.Itoa(int(after.Seconds())) + "s",
			Swap:    htmx.OuterHTML,
		},
	}
}

// lobby turns into the board once the game starts, pushed by the server.
func lobby(v service.GameView, errMsg string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var quickCheck m.Component = m.Fragment()
		if service.IsQuickMatch(v.Game) && v.CanThrow {
			quickCheck = m.Fragment(
				notice(t.QuickMatchWaiting()),
				QuickMatchCheck(v.Game.ID, 0),
			)
		}
		var leave m.Component = m.Fragment()
		if !v.Invited {
			leave = h.Div{Class: "mt-4"}.With(leaveButton(t, v))
		}
		return h.Div{
			ID:   "board",
			Data: boardSounds(ctx, v),
			Ext: m.Attrs(
				htmx.Attrs{Swap: htmx.OuterHTML},
				htmx.SSE{Swap: "board"},
			),
		}.With(
			gameTitle(v, nil, false, false),
			errorAlert(errMsg),
			quickCheck,
			lobbyPanel(ctx, gameLobby(t, v)),
			leave,
		)
	})
}

// leaveButton lets the viewer leave the game with all their players, after asking. In a
// game of one account alone that is what ending it means, and it says so. It is a form of
// its own: afterwards the page shows the game, or the start page from the lobby.
func leaveButton(t Texts, v service.GameView) m.Component {
	label, confirm := leaveTexts(t, v)
	return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/leave"), Data: h.Data{"confirm": confirm}}.With(
		h.Button{
			Type:  h.ButtonSubmit,
			Class: "rounded-full border border-board-red/50 px-3 py-1 text-sm font-semibold text-red-300 transition hover:bg-board-red/20",
			Text:  label,
		},
	)
}

// afterGame links on from a finished game to its tournament, or to its rematch, or starts
// one (no "new game" button here; the logo in the header leads home). The links are big
// buttons with an icon, in the colors of the card they sit on.
func afterGame(t Texts, v service.GameView, colors string) m.Component {
	if v.Game.TournamentID != nil {
		return h.A{Href: tournamentURL(*v.Game.TournamentID, ""), Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
			buttonIcon(trophyIcon),
			h.Span{Text: t.ToTournament()},
		)
	} else if v.RematchID != 0 {
		return h.A{Href: gameURL(v.RematchID, ""), Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
			buttonIcon(rematchIcon),
			h.Span{Text: t.ToRematch()},
		)
	} else if v.CanRematch() {
		return h.Form{Method: h.MethodPost, Action: gameURL(v.Game.ID, "/rematch")}.With(
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnBase, btnLarge, "mt-4 shadow-lg", colors)}.With(
				buttonIcon(rematchIcon),
				h.Span{Text: t.Rematch()},
			),
		)
	}
	return m.Fragment()
}

// Outlines of the icons of the after-game buttons (24×24, stroked).
const (
	trophyIcon  = "M16.5 18.75h-9m9 0a3 3 0 0 1 3 3h-15a3 3 0 0 1 3-3m9 0v-3.375c0-.621-.503-1.125-1.125-1.125h-.871M7.5 18.75v-3.375c0-.621.504-1.125 1.125-1.125h.872m5.007 0H9.497m5.007 0a7.454 7.454 0 0 1-.982-3.172M9.497 14.25a7.454 7.454 0 0 0 .981-3.172M5.25 4.236c-.982.143-1.954.317-2.916.52A6.003 6.003 0 0 0 7.73 9.728M5.25 4.236V4.5c0 2.108.966 3.99 2.48 5.228M5.25 4.236V2.721C7.456 2.41 9.71 2.25 12 2.25c2.291 0 4.545.16 6.75.47v1.516M7.73 9.728a6.726 6.726 0 0 0 2.748 1.35m8.272-6.842V4.5c0 2.108-.966 3.99-2.48 5.228m2.48-5.492a46.32 46.32 0 0 1 2.916.52 6.003 6.003 0 0 1-5.395 4.972m0 0a6.726 6.726 0 0 1-2.749 1.35m0 0a6.772 6.772 0 0 1-3.044 0"
	rematchIcon = "M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0 3.181 3.183a8.25 8.25 0 0 0 13.803-3.7M4.031 9.865a8.25 8.25 0 0 1 13.803-3.7l3.181 3.182m0-4.991v4.99"
)

// buttonIcon draws an icon outline before a button's label, a bit larger than the text
// and in its color; it keeps its size when a long label fills the button.
func buttonIcon(path string) m.Component {
	return svg.SVG{
		Xmlns:          "http://www.w3.org/2000/svg",
		ViewBox:        "0 0 24 24",
		Class:          "size-[1.25em] shrink-0",
		Fill:           "none",
		Stroke:         "currentColor",
		StrokeWidth:    "2",
		StrokeLinecap:  "round",
		StrokeLinejoin: "round",
		Aria:           &h.Aria{Hidden: "true"},
	}.With(
		svg.Path{D: path},
	)
}

func scores(v service.GameView, errMsg string, editing *throw.Dart, adding bool, historySize int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		p := progressOf(v)
		keypad := keypadShown(ctx, v, p, editing, adding)
		// hx-sync drops a request from anything inside (keypad, board, undo, …) while another
		// one is running, so a double tap or a tap on a dart and on undo together don't both count.
		var warnings []m.Component
		if p.running() {
			for _, b := range v.CameraWarnings {
				for _, w := range b.Warnings {
					warnings = append(warnings, h.Div{
						Class: "mb-4 rounded-2xl border border-amber-400/40 bg-amber-950 px-4 py-3 text-amber-200",
						Role:  "alert",
						Text:  warningText(t, b.Name, w),
					})
				}
			}
		}
		var finished m.Component = m.Fragment()
		if p.GameOver {
			// A game without a winner (game.Mode.NoWinner) is over at the round limit.
			var outcome m.Component
			if p.WinnerID != nil {
				outcome = h.Text(t.WinsGame(playerName(ctx, v, *p.WinnerID)))
			} else {
				outcome = h.Text(t.GameEnded())
			}
			var duration m.Component = m.Fragment()
			if d := p.Times.Game.Duration(); d > 0 {
				duration = h.Div{Class: "mt-1 font-semibold tabular-nums", Text: t.Duration(clock(d))}
			}
			finished = h.Div{
				Class: "relative mb-6 overflow-hidden rounded-3xl bg-gradient-to-br from-amber-300 via-amber-400 to-orange-500 p-6 text-pub-950 shadow-2xl shadow-amber-500/30 animate-dart-in",
				Role:  "status",
			}.With(
				h.Div{Class: "font-display text-5xl font-extrabold uppercase sm:text-6xl"}.With(outcome),
				duration,
				afterGame(t, v, "bg-pub-950 text-amber-300 hover:bg-pub-800"),
			)
		}
		var aborted m.Component = m.Fragment()
		if p.Aborted {
			aborted = h.Div{Class: "mb-6 rounded-3xl border border-white/10 bg-pub-800 p-6", Role: "status"}.With(
				h.Div{Class: "font-display text-4xl font-extrabold uppercase text-white/80", Text: abortedText(t, v.Game)},
				afterGame(t, v, "bg-white/10 hover:bg-white/20"),
			)
		}
		var ratings m.Component = m.Fragment()
		if rateable := v.Rateable(); len(rateable) > 0 {
			ratings = ratePlayers(ctx, v, rateable)
		}
		// Desktop: the players (the current one with the darts of the visit, below them the
		// bull-off and a correction) beside the board or the keypad, so a turn needs no
		// scrolling; history and statistics follow below. Narrow screens stack them.
		players := []m.Component{gameTitle(v, &p, mayChooseInput(v, p, editing, adding), keypad)}
		for i, l := range playerLines(t, v, p) {
			if i == 0 && (p.isCurrent(l.ID) || p.isWinner(l.ID)) {
				players = append(players, playerCard(ctx, v, p, l, keypad), turnControls(ctx, v, p))
			} else {
				players = append(players, playerRow(ctx, v, p, l, i == 1 && p.CurrentPlayerID != nil))
			}
		}
		players = append(players, inputPanel(v, p, editing, keypad))
		var controls m.Component
		if keypad {
			controls = keypadPanel(v, p, editing, adding)
		} else {
			controls = dartboardView(v, p, boardAction(v, p, editing))
		}
		return h.Div{
			ID:   "board",
			Data: boardSounds(ctx, v),
			Ext: m.Attrs(
				htmx.Attrs{Swap: htmx.OuterHTML, Sync: "this:drop"},
				htmx.SSE{Swap: "board"},
			),
		}.With(
			errorAlert(errMsg),
			m.If(v.HasLeft, h.Div{
				Class: "mb-4 rounded-2xl border border-white/15 bg-pub-800 px-4 py-3 text-white/70",
				Role:  "status",
				Text:  t.YouLeft(),
			}),
			m.Fragment(warnings...),
			finished,
			aborted,
			ratings,
			celebration(ctx, v, p),
			h.Div{Class: "grid items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)] lg:gap-6"}.With(
				h.Div{Class: "flex flex-col gap-2"}.With(players...),
				h.Div{Class: "relative"}.With(
					controls,
					visitScoreView(t, v, p),
				),
			),
			gameHistory(ctx, v, 0, historySize, editing == nil),
			gameStats(ctx, v),
		)
	})
}

// celebration shows the banners of a decided bull-off and of a won leg or set; the visit's
// score, also a bust or a 180, shows over the board (visitScoreView).
func celebration(ctx context.Context, v service.GameView, p progress) m.Component {
	t := T(ctx)
	var bullOff m.Component = m.Fragment()
	if player, decided := bullOffDecided(v, p); decided {
		bullOff = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-board-red to-board-green px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-board-cream shadow-lg",
			Text:  t.Starts(playerName(ctx, v, player)),
		}
	}
	var winner m.Component = m.Fragment()
	if p.SetWinner != nil {
		winner = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-sky-300 to-sky-500 px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-pub-950 shadow-lg shadow-sky-500/30",
			Text:  t.SetTo(playerName(ctx, v, *p.SetWinner)),
		}
	} else if p.LegWinner != nil {
		winner = h.Div{
			Class: "mb-4 animate-dart-in rounded-2xl bg-gradient-to-r from-amber-300 to-amber-500 px-4 py-3 text-center font-display text-3xl font-extrabold uppercase text-pub-950 shadow-lg shadow-amber-500/30",
			Text:  t.LegTo(playerName(ctx, v, *p.LegWinner)),
		}
	}
	return m.Fragment(
		bullOff,
		winner,
	)
}
