package view

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type AuthModel struct {
	Username       string // prefilled after a failed attempt
	Email          string
	Name           string
	Error          string
	Registration   bool   // whether new accounts may register
	CaptchaSiteKey string // empty without Turnstile
}

func authLogo(size string) h.Div {
	return h.Div{Class: h.Classes("mx-auto mb-4", size, "rounded-full bg-[radial-gradient(circle,var(--color-board-red)_0_14%,var(--color-board-green)_15%_26%,var(--color-board-cream)_27%_48%,var(--color-board-red)_49%_56%,var(--color-board-black)_57%)] shadow-2xl shadow-board-red/30 ring-4 ring-white/10")}
}

func authCard(title string, children ...m.Component) h.Div {
	return h.Div{Class: "mx-auto mt-6 max-w-md"}.With(
		h.Div{Class: "mb-6 text-center"}.With(
			authLogo("size-20"),
			h.H1{Class: "font-display text-5xl font-extrabold uppercase tracking-wide text-board-cream", Text: title},
		),
		panelSection("flex flex-col gap-4").With(children...),
	)
}

func formField(label, hint string, input h.Input) h.Div {
	input.ID = input.Name
	input.Class = inputClass
	return h.Div{}.With(
		h.Label{For: input.ID, Class: labelClass, Text: label},
		input,
		m.If(hint != "", h.P{Class: hintClass, Text: hint}),
	)
}

// Landing is the start page for visitors and the about page for everyone.
func Landing(registration bool, user string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		const hint = "mx-auto mt-3 max-w-2xl text-sm text-white/50"
		actions := h.Div{Class: "mt-6 flex flex-wrap justify-center gap-3"}
		if user == "" {
			actions = actions.With(h.A{Href: "/login", Class: h.Classes(btnPrimary, btnLarge), Text: t.Login()})
			if registration {
				actions = actions.With(h.A{Href: "/register", Class: h.Classes(btnSecondary, btnLarge), Text: t.Register()})
			} else {
				// Greyed out instead of left out, so nobody looks for it.
				actions = actions.With(h.Button{
					Type: h.ButtonButton, Disabled: true, Title: t.RegistrationClosed(), Text: t.Register(),
					Class: h.Classes(btnSecondary, btnLarge, "cursor-not-allowed hover:bg-transparent"),
				})
			}
		} else {
			actions = actions.With(h.A{Href: "/", Class: h.Classes(btnPrimary, btnLarge), Text: t.HomeTitle()})
		}
		var features []m.Component
		for i := range 4 {
			features = append(features, panelSection("").With(
				h.H2{Class: "font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream", Text: t.LandingFeatureTitle(i)},
				h.P{Class: "mt-1 text-white/65", Text: t.LandingFeatureText(i)},
			))
		}
		return pageLayout(ctx, "", user, h.Div{Class: "mx-auto mt-6 max-w-4xl text-center"}.With(
			authLogo("size-24"),
			h.H1{Class: "font-display text-6xl font-extrabold uppercase tracking-wide text-board-cream sm:text-7xl", Text: "darts-o-mat"},
			h.P{Class: "mx-auto mt-4 max-w-2xl text-lg text-white/70", Text: t.LandingLead()},
			actions.With(h.A{Href: t.ProjectPageURL(), Class: h.Classes(btnSecondary, btnLarge), Target: "_blank", Rel: "noopener", Text: t.ProjectPage()}),
			m.If(user == "" && !registration, h.P{Class: hint, Text: t.RegistrationClosed()}),
			h.P{Class: hint, Text: t.ProjectPageHint()},
			h.Div{Class: "mt-10 grid gap-4 text-left sm:grid-cols-2 lg:grid-cols-4"}.With(features...),
		))
	})
}

func usernameInput(username string) h.Input {
	return h.Input{
		Type: h.InputText, Name: "username", Value: &username,
		Autocomplete: "username", Autocapitalize: "none", Required: true, Autofocus: true,
	}
}

func authSubmit(text string) h.Button {
	return h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, "py-3 font-display text-2xl uppercase"), Text: text}
}

func Login(model AuthModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var register m.Component
		if model.Registration {
			register = h.A{Href: "/register", Class: linkClass, Text: t.Register()}
		} else {
			register = h.Text(t.RegistrationClosed())
		}
		return pageLayout(ctx, t.Login(), "", authCard(t.Login(),
			errorAlert(model.Error),
			h.Form{Method: h.MethodPost, Action: "/login", Class: "flex flex-col gap-4"}.With(
				formField(t.Username(), "", usernameInput(model.Username)),
				formField(t.Password(), "", h.Input{Type: h.InputPassword, Name: "password", Autocomplete: "current-password", Required: true}),
				authSubmit(t.Login()),
			),
			h.P{Class: "text-center text-white/60", Text: t.NoAccountYet() + " "}.With(register),
		))
	})
}

func Register(model AuthModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var content m.Component
		if model.Registration {
			username := usernameInput(model.Username)
			username.Pattern = new(`[A-Za-z0-9._\-]{3,32}`)
			form := h.Form{Method: h.MethodPost, Action: "/register", Class: "flex flex-col gap-4"}.With(
				formField(t.Username(), t.UsernameHint(), username),
				formField(t.EmailOptional(), t.EmailHint(), h.Input{
					Type: h.InputEmail, Name: "email", Value: &model.Email, Autocomplete: "email", Autocapitalize: "none",
				}),
				formField(t.DisplayName(), t.DisplayNameHint(), h.Input{
					Type: h.InputText, Name: "name", Value: &model.Name, Autocomplete: "nickname",
				}),
				formField(t.Password(), t.PasswordHint(), h.Input{
					Type: h.InputPassword, Name: "password", Autocomplete: "new-password", MinLength: new(uint(8)), Required: true,
				}),
			)
			if model.CaptchaSiteKey != "" {
				form = form.With(
					h.Script{Src: "https://challenges.cloudflare.com/turnstile/v0/api.js", Async: true, Defer: true},
					h.Div{Class: "cf-turnstile", Data: h.Data{"sitekey": model.CaptchaSiteKey, "theme": "dark", "language": string(i18n.From(ctx))}},
				)
			}
			content = form.With(authSubmit(t.CreateAccount()))
		} else {
			content = h.P{Text: t.RegistrationClosed()}
		}
		return pageLayout(ctx, t.Register(), "", authCard(t.Register(),
			errorAlert(model.Error),
			content,
			h.P{Class: "text-center text-white/60", Text: t.AlreadyRegistered() + " "}.With(
				h.A{Href: "/login", Class: linkClass, Text: t.Login()},
			),
		))
	})
}
