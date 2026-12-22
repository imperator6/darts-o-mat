package view

import (
	"context"
	"maps"
	"net/url"
	"slices"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// Tailwind classes shared by the pages. They are written out in full here, so Tailwind
// finds them when scanning the Go files (see tailwind.css).
const (
	btnBase      = "inline-flex items-center justify-center gap-2 rounded-xl px-4 py-2.5 font-semibold transition active:scale-95 disabled:opacity-40"
	btnPrimary   = btnBase + " bg-board-green text-white shadow-lg shadow-board-green/25 hover:brightness-110"
	btnAccent    = btnBase + " bg-amber-400 text-pub-950 shadow-lg shadow-amber-400/20 hover:bg-amber-300"
	btnSecondary = btnBase + " border border-white/15 text-white/80 hover:bg-white/10"
	btnDanger    = btnBase + " border border-board-red/50 text-red-300 hover:bg-board-red/20"
	btnSmall     = "px-3 py-1.5 text-sm"
	btnLarge     = "px-6 py-3 font-display text-2xl uppercase"

	inputClass = "w-full rounded-xl border border-white/10 bg-pub-950/70 px-4 py-2.5 text-white placeholder-white/30 outline-none transition focus:border-board-green focus:ring-2 focus:ring-board-green/40"
	labelClass = "mb-2 block text-xs font-semibold uppercase tracking-widest text-white/50"
	hintClass  = "mt-1.5 text-sm text-white/50"
	linkClass  = "font-semibold text-emerald-300 underline-offset-4 hover:underline"
)

func panelSection(classes string) h.Section {
	return h.Section{Class: h.Classes("rounded-3xl border border-white/10 bg-pub-900 p-5 shadow-xl shadow-black/30", classes)}
}

func scoreHeading(label string) h.Th {
	return h.Th{Class: "py-2 text-right font-semibold", Text: label}
}

func gameTable(headings, rows []m.Component) h.Div {
	return h.Div{Class: "overflow-x-auto"}.With(h.Table{Class: "w-full text-sm tabular-nums"}.With(
		h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(h.Tr{}.With(headings...)),
		h.Tbody{Class: "divide-y divide-white/5"}.With(rows...),
	))
}

func pageTitle(title, subtitle string) h.Div {
	return h.Div{Class: "mb-6"}.With(
		h.H1{Class: "font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl", Text: title},
		m.If(subtitle != "", h.P{Class: "mt-1 max-w-2xl text-white/60", Text: subtitle}),
	)
}

func sectionTitle(title string) h.H2 {
	return h.H2{Class: "mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: title}
}

func errorAlert(msg string) m.Component {
	return alert(Alert{Text: msg})
}

func alert(a Alert) m.Component {
	if a.Text == "" {
		return m.Fragment()
	}
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		box := h.Div{
			Class: "mb-4 animate-shake rounded-2xl border border-board-red/50 bg-board-red/15 px-4 py-3 text-red-200",
			Role:  "alert", Text: a.Text,
		}
		if a.Game != 0 {
			box = box.With(h.Text(" "), h.A{Href: gameURL(a.Game, ""), Class: linkClass, Text: t.ToGame()})
		} else if a.Tournament != 0 {
			box = box.With(h.Text(" "), h.A{Href: tournamentURL(a.Tournament, ""), Class: linkClass, Text: "🏆 " + t.ToTournament()})
		}
		if a.Retry != nil {
			box = box.With(h.Form{
				Method: h.MethodPost, Action: a.Retry.Action, Class: "mt-3",
				Data: h.Data{"confirm": a.Retry.Confirm},
			}.With(
				m.For(a.retryFields(), func(f hiddenField) h.Input {
					return h.Input{Type: h.InputHidden, Name: f.name, Value: &f.value}
				}),
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.LeaveAndRetry()},
			))
		}
		return box
	})
}

func notice(msg string) m.Component {
	return m.If(msg != "", h.Div{
		Class: "mb-4 rounded-2xl border border-board-green/50 bg-board-green/15 px-4 py-3 text-emerald-200",
		Role:  "status", Text: msg,
	})
}

func choice(name, value, label string, checked bool) h.Label {
	return h.Label{Class: "cursor-pointer"}.With(
		h.Input{Type: h.InputRadio, Name: name, Value: &value, Checked: checked, Class: "peer sr-only"},
		h.Span{
			Class: "block rounded-xl border border-white/10 bg-pub-800 px-4 py-2 font-semibold text-white/70 transition hover:border-white/30 peer-checked:border-board-cream peer-checked:bg-board-cream peer-checked:text-pub-950 peer-focus-visible:ring-2 peer-focus-visible:ring-amber-400",
			Text:  label,
		},
	)
}

// boardSelect preselects the last board used when joining or accepting.
func boardSelect(t Texts, boards []board.Board, required bool) m.Component {
	if len(boards) == 0 {
		return m.Fragment()
	}
	preselected := defaultBoard(boards)
	return h.Label{Class: "flex items-center gap-2 text-sm text-white/70", Text: "📷"}.With(
		h.Span{Class: "sr-only", Text: t.Board()},
		h.Select{Name: "board_id", Class: h.Classes(inputClass, "w-auto! py-2!")}.With(
			m.If(!required, h.Option{Value: new(""), Text: t.NoBoard()}),
			m.For(boards, func(b board.Board) h.Option {
				return h.Option{Value: new(strconv.FormatInt(b.ID, 10)), Selected: b.ID == preselected, Text: b.Name}
			}),
		),
	)
}

func checkboxLabel(id, name, value string, checked bool, label ...m.Component) h.Label {
	return h.Label{For: id, Class: "flex cursor-pointer items-center gap-3 rounded-xl px-2 py-1.5 hover:bg-white/5"}.With(
		h.Input{Type: h.InputCheckbox, ID: id, Name: name, Value: &value, Checked: checked, Class: "size-5 rounded accent-emerald-500"},
		h.Span{}.With(label...),
	)
}

func statTile(value, label string) h.Div {
	return h.Div{Class: "rounded-2xl bg-pub-800 px-3 py-3 text-center"}.With(
		h.Div{Class: "font-display text-4xl leading-none font-extrabold tabular-nums", Text: value},
		h.Div{Class: "mt-1 text-xs uppercase tracking-widest text-white/50", Text: label},
	)
}

func statRow(label, value string) h.Div {
	return h.Div{Class: "flex justify-between gap-4 py-2"}.With(
		h.Dt{Class: "text-white/60", Text: label},
		h.Dd{Class: "font-semibold tabular-nums", Text: value},
	)
}

func statusBadge(text, colors string) h.Span {
	return h.Span{Class: h.Classes("rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wider", colors), Text: text}
}

// Alert is an error message, with a link to the game or tournament it is about if there
// is one, and maybe the offer to leave it and send the form again (Retry).
type Alert struct {
	Text       string
	Game       int64
	Tournament int64
	Retry      *Retry
}

// Retry offers to leave the game or tournament of an Alert, where a player of the account
// has their seat (service.PlayerBusyError), and to send the form that failed again, with
// the values it sent; the form's handler leaves first (leave_game, leave_tournament).
type Retry struct {
	Action  string     // where the form went
	Form    url.Values // what it sent
	Confirm string     // the question before leaving, like that of the button to leave
}

// hiddenField is a hidden field of a form.
type hiddenField struct {
	name, value string
}

// retryFields are the hidden fields of the alert's Retry: the values the form sent, in a
// fixed order, and the game or tournament to leave first.
func (a Alert) retryFields() []hiddenField {
	var fields []hiddenField
	for _, name := range slices.Sorted(maps.Keys(a.Retry.Form)) {
		if name == "leave_game" || name == "leave_tournament" {
			continue
		}
		for _, value := range a.Retry.Form[name] {
			fields = append(fields, hiddenField{name, value})
		}
	}
	if a.Game != 0 {
		return append(fields, hiddenField{"leave_game", strconv.FormatInt(a.Game, 10)})
	}
	return append(fields, hiddenField{"leave_tournament", strconv.FormatInt(a.Tournament, 10)})
}
