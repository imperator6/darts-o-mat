package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
	"github.com/sj14/darts-o-mat/internal/server/caller"
	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func settingsForm(action string) h.Form {
	return h.Form{Method: h.MethodPost, Action: action, Class: "mt-4 flex flex-wrap items-center gap-3"}
}

// Changing a choice submits immediately. Without JavaScript the button does.
func settingsChoice(action string, controls ...m.Component) h.Form {
	form := settingsForm(action)
	form.Data = h.Data{"submit-on-change": ""}
	return form.With(controls...).With(h.Noscript{}.With(h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: "OK"}))
}

func passwordInput(name, label string) h.Input {
	return h.Input{
		Type: h.InputPassword, Name: name, Class: h.Classes(inputClass, "max-w-xs"),
		Placeholder: label, Aria: &h.Aria{Label: label}, Required: true, Autocomplete: "current-password",
	}
}

// Settings shows the account and its guests. The only remaining admin cannot delete their account.
func Settings(acc account.Account, p player.Player, guests []player.Player, lastAdmin bool, errMsg, info string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		newPassword := passwordInput("password", t.NewPassword())
		newPassword.Autocomplete = "new-password"
		newPassword.MinLength = new(uint(8))
		deletion := panelSection("mt-6 border-board-red/40").With(h.H2{Class: labelClass, Text: t.DeleteAccountTitle()})
		if lastAdmin {
			deletion = deletion.With(h.P{Class: hintClass, Text: t.ErrLastAdmin()})
		} else {
			form := settingsForm("/settings/delete")
			form.Data = h.Data{"confirm": t.DeleteAccountConfirm()}
			deletion = deletion.With(
				h.P{Class: hintClass, Text: t.DeleteAccountHint()},
				form.With(
					passwordInput("password", t.Password()),
					h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.DeleteAccountButton()},
				),
			)
		}
		return pageLayout(ctx, t.NavSettings(), acc.Username, h.Div{Class: "mx-auto max-w-3xl"}.With(
			pageTitle(t.NavSettings(), ""),
			errorAlert(errMsg),
			notice(info),
			panelSection("").With(
				h.H2{Class: labelClass, Text: t.AccentColor()},
				h.P{Class: hintClass, Text: t.AccentColorHint()},
				settingsChoice("/settings/color",
					h.Label{Class: "cursor-pointer"}.With(
						h.Input{Type: h.InputRadio, Name: "color", Value: new(""), Class: "peer sr-only", Checked: p.ChosenColor() == ""},
						h.Span{Class: "flex h-10 items-center gap-2 rounded-full border border-white/20 px-4 text-sm font-semibold text-white/80 peer-checked:border-white peer-checked:text-white peer-focus-visible:ring-2 peer-focus-visible:ring-white/70"}.With(
							h.Span{Class: h.Classes("size-4 rounded-full", accents[p.Accent()].Swatch)},
							h.Text(t.ColorAuto()),
						),
					),
					m.For(player.Colors, func(color string) h.Label {
						label := t.ColorName(color)
						return h.Label{Class: "cursor-pointer", Title: label}.With(
							h.Input{
								Type: h.InputRadio, Name: "color", Value: &color, Class: "peer sr-only",
								Checked: p.ChosenColor() == color, Aria: &h.Aria{Label: label},
							},
							h.Span{Class: h.Classes("block size-10 rounded-full ring-2 ring-transparent ring-offset-2 ring-offset-pub-900 peer-checked:ring-white peer-focus-visible:ring-white/70", accents[color].Swatch)},
						)
					}),
				),
			),
			panelSection("mt-6").With(
				h.H2{Class: labelClass, Text: t.Email()},
				h.P{Class: hintClass, Text: t.EmailHint()},
				settingsForm("/settings/email").With(
					h.Input{
						Type: h.InputEmail, Name: "email", Value: &acc.Email, Class: h.Classes(inputClass, "max-w-xs"),
						Autocomplete: "email", Autocapitalize: "none", Aria: &h.Aria{Label: t.Email()},
					},
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.SaveEmail()},
				),
			),
			panelSection("mt-6").With(
				h.H2{Class: labelClass, Text: t.ChangePasswordTitle()},
				h.P{Class: hintClass, Text: t.ChangePasswordHint()},
				settingsForm("/settings/password").With(
					// Tell password managers which login to update.
					h.Input{Type: h.InputText, Name: "username", Value: &acc.Username, Autocomplete: "username", Class: "hidden", Aria: &h.Aria{Hidden: "true"}, TabIndex: new(-1)},
					passwordInput("current", t.CurrentPassword()),
					newPassword,
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.ChangePasswordButton()},
				),
			),
			panelSection("mt-6").With(
				h.H2{Class: labelClass, Text: t.Incognito()},
				h.P{Class: hintClass, Text: t.IncognitoHint()},
				settingsChoice("/settings/invisible", checkboxLabel("invisible", "invisible", "1", acc.Invisible, h.Text(t.AppearOffline()))),
			),
			panelSection("mt-6").With(
				h.H2{Class: labelClass, Text: t.Guests()},
				h.P{Class: hintClass, Text: t.GuestsHint()},
				m.If(len(guests) == 0, h.P{Class: "mt-4 text-white/50", Text: t.NoGuests()}),
				h.Ul{Class: "mt-2 divide-y divide-white/10"}.With(
					m.For(guests, func(g player.Player) h.Li {
						return h.Li{Class: "flex items-center justify-between gap-2 py-2"}.With(
							h.Span{Text: g.Name},
							h.Form{Method: h.MethodPost, Action: "/guests/" + strconv.FormatInt(g.ID, 10) + "/delete", Data: h.Data{"confirm": t.DeleteGuestConfirm(g.Name)}}.With(
								h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.DeleteGuest()},
							),
						)
					}),
				),
			),
			m.If(acc.Admin, panelSection("mt-6").With(
				h.H2{Class: labelClass, Text: t.AdminTitle()},
				h.P{Class: hintClass, Text: t.AdminLinkHint()},
				h.A{Href: "/admin", Class: h.Classes(btnSecondary, "mt-4 inline-flex"), Text: t.OpenAdmin()},
			)),
			deletion,
			callerSettings(t, caller.Voices(ctx)),
		))
	})
}

func callerSettings(t Texts, voices []caller.Voice) m.Component {
	return m.If(len(voices) > 0, panelSection("mt-6").With(
		h.H2{Class: labelClass, Text: t.Caller()},
		h.P{Class: hintClass, Text: t.CallerHint()},
		h.Div{Class: "mt-4 flex flex-wrap items-center gap-3"}.With(
			checkboxLabel("caller-enabled", "", "", false, h.Text(t.EnableCaller())),
			checkboxLabel("caller-darts", "", "", false, h.Text(t.AnnounceDarts())),
		),
		h.Div{Class: "mt-4"}.With(
			h.Label{For: "caller-voice", Class: "mb-2 block", Text: t.CallerVoice()},
			h.Select{ID: "caller-voice", Class: inputClass}.With(
				m.For(voices, func(v caller.Voice) h.Option {
					language := v.Language
					if l, ok := i18n.Parse(language); ok {
						language = languageName(l)
					}
					return h.Option{Value: &v.ID, Text: v.Name + " (" + language + ")"}
				}),
			),
		),
		h.Div{Class: "mt-4 flex flex-wrap items-center gap-3"}.With(
			h.Label{For: "caller-volume", Text: t.CallerVolume()},
			h.Input{ID: "caller-volume", Type: h.InputRange, Min: "0", Max: "100", Value: new("50"), Class: "accent-emerald-500"},
			h.Span{ID: "caller-percent", Text: t.Percent(0.5)},
		),
		h.P{ID: "caller-storage", Hidden: true, Role: "status", Class: hintClass, Text: t.CallerStorage()},
		h.Script{Src: "/static/caller-settings.js", Defer: true},
	))
}
