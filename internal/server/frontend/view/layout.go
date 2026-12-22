package view

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/common/buildinfo"
	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/common/update"
	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// pageLayout frames every page. An empty user hides the account navigation.
func pageLayout(ctx context.Context, title, user string, children ...m.Component) m.Component {
	t := T(ctx)
	lang := i18n.From(ctx)
	if title != "" {
		title += " · "
	}
	var nav m.Component = m.Fragment()
	if user != "" {
		nav = navigation(t, lang, user)
	}
	footer := h.Footer{Class: "mx-auto max-w-6xl px-4 pb-8 text-center text-xs text-white/40"}.With(
		h.A{Href: buildinfo.ProjectURL, Class: "hover:text-white/70", Target: "_blank", Rel: "noopener", Text: "darts-o-mat " + buildinfo.Version()},
		h.A{Href: "/about", Class: "ml-3 hover:text-white/70", Text: t.About()},
		m.For(page.Names, func(name page.Name) h.A {
			return h.A{Href: PagePath(name), Class: "ml-3 hover:text-white/70", Text: pageTitleOf(ctx, name)}
		}),
	)
	if v, ok := update.Available(); ok {
		footer = footer.With(h.A{
			Href: buildinfo.ProjectURL + "/releases/latest", Target: "_blank", Rel: "noopener",
			Class: "ml-3 font-semibold text-amber-300 hover:text-amber-200", Text: t.NewVersion(v),
		})
	}
	return m.Fragment(h.Doctype(), h.HTML{Lang: string(lang), Class: "dark"}.With(
		h.Head{}.With(
			h.Meta{Charset: "utf-8"},
			h.Meta{Name: "viewport", Content: "width=device-width, initial-scale=1"},
			h.Meta{Name: "theme-color", Content: "#0f1115"},
			h.Title{Text: title + "darts-o-mat"},
			h.Link{Rel: "icon", Href: "/static/favicon.svg", Type: "image/svg+xml"},
			h.Link{Rel: "apple-touch-icon", Href: "/static/apple-touch-icon.png"},
			h.Link{Rel: "preload", Href: "/static/barlow-condensed-800.woff2", As: "font", Type: "font/woff2", CrossOrigin: new("")},
			h.Link{Rel: "preload", Href: "/static/roboto-condensed-latin.woff2", As: "font", Type: "font/woff2", CrossOrigin: new("")},
			h.Link{Rel: "stylesheet", Href: "/static/tailwind.css"},
			h.Script{Src: "/static/htmx.min.js"},
			h.Script{Src: "/static/htmx-ext-sse.min.js"},
			h.Script{Src: "/static/forms.js", Defer: true},
			h.Script{Src: "/static/sounds.js", Defer: true},
			h.Script{Src: "/static/connection.js", Defer: true},
		),
		h.Body{Class: "min-h-screen text-white antialiased"}.With(
			h.Header{Class: "border-b border-white/10 bg-pub-950/80"}.With(
				h.Div{Class: "mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3"}.With(
					h.A{Href: "/", Class: "flex items-center gap-2 font-display text-2xl font-extrabold uppercase tracking-wide"}.With(
						h.Span{Class: "grid size-9 place-items-center rounded-full bg-[radial-gradient(circle,var(--color-board-red)_0_22%,var(--color-board-green)_23%_40%,var(--color-board-cream)_41%_62%,var(--color-board-black)_63%)] ring-2 ring-white/20"},
						h.Text("darts"), h.Span{Class: "text-board-red", Text: "-o-"}, h.Text("mat"),
					),
					nav,
				),
			),
			h.Div{
				ID: "offline", Hidden: true, Role: "alert", Text: t.Offline(),
				Class: "sticky top-0 z-50 border-b border-amber-400/40 bg-amber-950 px-4 py-2 text-center text-sm font-semibold text-amber-200",
			},
			h.Main{Class: "mx-auto max-w-6xl px-4 py-6 pb-16"}.With(children...),
			footer,
		),
	))
}

func navigation(t Texts, lang i18n.Lang, user string) h.Nav {
	const item = "rounded-lg px-3 py-1.5 text-white/70 hover:bg-white/10 hover:text-white"
	return h.Nav{Class: "flex flex-wrap items-center gap-1 text-sm font-semibold"}.With(
		h.A{Href: "/lobbies", Class: item, Text: t.OpenGames()},
		h.A{Href: "/stats", Class: item, Text: t.NavStats()},
		h.A{Href: "/friends", Class: item, Text: t.NavFriends()},
		h.A{Href: "/boards", Class: item, Text: t.NavBoards()},
		h.Button{
			Type: h.ButtonButton, ID: "sound-toggle", Hidden: true, Class: item, Text: t.SoundOn(),
			Data: h.Data{"on": t.SoundOn(), "off": t.SoundOff(), "blocked": t.SoundBlocked()},
		},
		h.A{Href: "/settings", Class: "rounded-lg px-2 py-1.5 text-white/50 hover:bg-white/10 hover:text-white", Title: t.NavSettings(), Text: user},
		languageChoice(t, lang),
		h.Form{Method: h.MethodPost, Action: "/logout"}.With(
			h.Button{Type: h.ButtonSubmit, Class: "rounded-lg border border-white/15 px-3 py-1.5 text-white/70 hover:bg-white/10", Text: t.Logout()},
		),
	)
}

func languageChoice(t Texts, lang i18n.Lang) h.Form {
	return h.Form{
		Method: h.MethodPost, Action: "/language", Class: "flex items-center",
		Data: h.Data{"submit-on-change": ""},
	}.With(
		h.Label{Class: "sr-only", For: "language", Text: t.Language()},
		h.Select{
			ID: "language", Name: "language", Title: t.Language() + ": " + languageName(lang),
			Class: "rounded-lg border border-white/15 bg-pub-950 px-2 py-1 text-lg",
		}.With(
			m.For(i18n.Supported, func(l i18n.Lang) h.Option {
				return h.Option{Value: new(string(l)), Selected: lang == l, Aria: &h.Aria{Label: languageName(l)}, Text: languageFlag(l)}
			}),
		),
		h.Noscript{}.With(h.Button{Type: h.ButtonSubmit, Class: "ml-1 rounded-lg px-2 py-1.5 text-white/70 hover:bg-white/10", Text: "OK"}),
	)
}
