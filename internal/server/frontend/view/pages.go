package view

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// Page displays the imprint or privacy policy as plain text with line breaks.
func Page(user string, name page.Name, text string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		title := pageTitleOf(ctx, name)
		var content m.Component
		if text == "" {
			content = h.P{Class: "text-white/50", Text: pageMissingOf(ctx, name)}
		} else {
			content = h.Div{Class: "whitespace-pre-line break-words text-white/80", Text: text}
		}
		return pageLayout(ctx, title, user, h.Div{Class: "mx-auto max-w-3xl"}.With(
			pageTitle(title, ""),
			panelSection("").With(content),
		))
	})
}

// PagePath is the address of a page: /imprint, /privacy.
func PagePath(name page.Name) string {
	return "/" + string(name)
}

// pageTitleOf is the heading of a page in the language of the request.
func pageTitleOf(ctx context.Context, name page.Name) string {
	switch name {
	case page.Imprint:
		return T(ctx).Imprint()
	case page.Privacy:
		return T(ctx).Privacy()
	}
	return string(name)
}

// pageMissingOf says that a page has no text yet.
func pageMissingOf(ctx context.Context, name page.Name) string {
	if name == page.Privacy {
		return T(ctx).NoPrivacy()
	}
	return T(ctx).NoImprint()
}
