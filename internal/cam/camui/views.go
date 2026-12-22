package camui

import (
	"context"
	"slices"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/common/update"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// boardNav is what the pages of a board need to switch between the boards.
type boardNav struct {
	Boards  []camapp.Board // all, in order
	Current int            // ID of the board the page is about
}

// Board returns the current board.
func (n boardNav) Board() camapp.Board {
	i := slices.IndexFunc(n.Boards, func(b camapp.Board) bool { return b.ID == n.Current })
	if i < 0 {
		return camapp.Board{}
	}
	return n.Boards[i]
}

func boardURL(id int) string {
	return "/board/" + strconv.Itoa(id)
}

func devicesURL(board int) string {
	return "/devices?board=" + strconv.Itoa(board)
}

func boardActionURL(id int, action string) string {
	return boardURL(id) + "/" + action
}

func camURL(name, suffix string) string {
	return "/cam/" + name + suffix
}

// layout is the frame of every page; board is the one the page belongs to, whose pages
// the navigation leads to.
func layout(ctx context.Context, title string, board int, children ...m.Component) m.Component {
	t := T(ctx)
	var release m.Component = m.Fragment()
	if v, ok := update.Available(); ok {
		release = h.A{
			Href:   buildinfo.ProjectURL + "/releases/latest",
			Class:  "ml-3 font-semibold text-amber-300 hover:text-amber-200",
			Target: "_blank",
			Rel:    "noopener",
			Text:   t.NewVersion(v),
		}
	}
	return m.Fragment(
		h.Doctype(),
		h.HTML{Lang: string(i18n.From(ctx)), Class: "dark"}.With(
			h.Head{}.With(
				h.Meta{Charset: "utf-8"},
				h.Meta{Name: "viewport", Content: "width=device-width, initial-scale=1"},
				h.Title{Text: title + " · darts-o-cam"},
				h.Link{Rel: "icon", Href: "/static/favicon.svg", Type: "image/svg+xml"},
				h.Link{Rel: "stylesheet", Href: "/static/tailwind.css"},
				h.Script{Src: "/static/htmx.min.js"},
				h.Script{Src: "/static/htmx-ext-sse.min.js"},
				h.Script{Src: "/static/calibration.js", Defer: true},
			),
			h.Body{Class: "min-h-screen text-white antialiased"}.With(
				h.Header{Class: "border-b border-white/10 bg-pub-950/80"}.With(
					h.Div{Class: "mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3"}.With(
						h.A{Href: "/", Class: "font-display text-2xl font-extrabold uppercase tracking-wide"}.With(
							h.Text("📷 darts"),
							h.Span{Class: "text-board-red", Text: "-o-"},
							h.Text("cam"),
						),
						h.Nav{Class: "flex flex-wrap items-center gap-1 text-sm font-semibold"}.With(
							h.A{
								Href:  boardURL(board),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavCameras(),
							},
							h.A{
								Href:  devicesURL(board),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavAddCamera(),
							},
							h.A{
								Href:  boardActionURL(board, "settings"),
								Class: "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white",
								Text:  t.NavSettings(),
							},
						),
					),
				),
				h.Main{Class: "mx-auto max-w-6xl px-4 py-6 pb-16"}.With(children...),
				h.Footer{Class: "mx-auto max-w-6xl px-4 pb-8 text-center text-xs text-white/40"}.With(
					h.A{Href: buildinfo.ProjectURL, Class: "hover:text-white/70", Target: "_blank", Rel: "noopener", Text: "darts-o-cam " + buildinfo.Version()},
					release,
				),
			),
		),
	)
}

func title(text string) m.Component {
	return h.H1{
		Class: "mb-3 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl",
		Text:  text,
	}
}

func sectionTitle(text string) m.Component {
	return h.H2{Class: "mt-8 mb-3 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: text}
}

func errorAlert(msg string) m.Component {
	if msg != "" {
		return h.Div{
			Class: "mb-4 rounded-2xl border border-board-red/50 bg-board-red/15 px-4 py-3 text-red-200",
			Role:  "alert",
			Text:  msg,
		}
	}
	return m.Fragment()
}

func badge(text, colors string) m.Component {
	return h.Span{
		Class: h.Classes("rounded-full px-2.5 py-0.5 text-xs font-semibold uppercase tracking-wider", colors),
		Text:  text,
	}
}

func backLink(t Texts, href string) m.Component {
	return h.P{Class: "mt-6"}.With(
		h.A{Href: href, Class: linkClass, Text: "← " + t.Back()},
	)
}

// boardTabs switches between the boards; with only one there is nothing to choose.
func boardTabs(boards []camapp.Board, current int, page string) m.Component {
	if len(boards) > 1 {
		var links []m.Component
		for _, b := range boards {
			links = append(links, h.A{
				Href:  boardURL(b.ID) + page,
				Class: h.Classes(btnSmall, h.ClassIf(b.ID == current, btnPrimary), h.ClassIf(b.ID != current, btnSecondary)),
				Text:  b.Name,
			},
			)
		}
		return h.Nav{Class: "mb-4 flex flex-wrap gap-2"}.With(links...)
	}
	return m.Fragment()
}

func notice(text, colors string) m.Component {
	return h.Div{Class: h.Classes("mb-4 rounded-2xl border px-4 py-3", colors), Role: "status", Text: text}
}
