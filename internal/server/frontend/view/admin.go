package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/page"
	"github.com/sj14/darts-o-mat/internal/server/domain/site"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// AdminModel is what the admin page shows.
type AdminModel struct {
	Stats             site.Stats
	Admins            []account.Account // ordered by username
	Pages             map[page.Name]string
	Registration      bool
	Captcha           bool
	CaptchaConfigured bool              // the server has the keys to enable the captcha
	Accounts          []account.Account // newest accounts or search results
	MoreAccounts      bool
	Search            string
	Saved             bool
	Error             string
}

// Admin shows the server statistics, registration, accounts and page texts.
func Admin(user string, model AdminModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return pageLayout(ctx, t.AdminTitle(), user, h.Div{Class: "mx-auto max-w-3xl"}.With(
			pageTitle(t.AdminTitle(), t.AdminHint()),
			errorAlert(model.Error),
			m.If(model.Saved, notice(t.Saved())),
			h.Div{Class: "flex flex-col gap-6"}.With(
				adminStats(ctx, model.Stats),
				adminRegistration(t, model),
				adminList(t, model.Admins),
				adminAccounts(ctx, model),
				m.For(page.Names, func(name page.Name) h.Section {
					id := "page-" + string(name)
					text := model.Pages[name]
					return panelSection("").With(
						h.Form{Method: h.MethodPost, Action: "/admin/pages/" + string(name), Class: "flex flex-col gap-3"}.With(
							h.Label{For: id, Class: labelClass, Text: pageTitleOf(ctx, name)},
							h.P{Class: hintClass, Text: t.PageHint()},
							h.Textarea{
								ID: id, Name: "text", Rows: new(uint(12)), MaxLength: new(uint(page.MaxLen)),
								Class: h.Classes(inputClass, "font-mono text-sm"), Text: text,
							},
							h.Div{Class: "flex flex-wrap items-center gap-3"}.With(
								h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.SavePage()},
								m.If(text != "", h.A{Href: PagePath(name), Class: linkClass, Text: t.ShowPage()}),
							),
						),
					)
				}),
			),
		))
	})
}

func adminStats(ctx context.Context, s site.Stats) h.Section {
	t := T(ctx)
	const list = "divide-y divide-white/5 text-sm"
	return panelSection("").With(
		sectionTitle(t.SiteStatsTitle()),
		h.P{Class: hintClass, Text: t.SiteStatsHint(site.RecentDays)},
		h.Div{Class: "mt-3 grid grid-cols-2 gap-2 sm:grid-cols-4"}.With(
			statTile(strconv.Itoa(s.Accounts.Total), t.AccountsTitle()),
			statTile(strconv.Itoa(s.Games.Completed), t.Games()),
			statTile(strconv.Itoa(s.Darts.Recent), t.RecentDarts(site.RecentDays)),
			statTile(strconv.Itoa(s.Boards.Total), t.NavBoards()),
		),
		h.Div{Class: "mt-4 grid gap-x-6 md:grid-cols-2"}.With(
			h.Dl{Class: list}.With(
				statRow(t.ActiveAccounts(site.ActiveDays), strconv.Itoa(s.Accounts.Active)),
				statRow(t.ActiveAccounts(site.RecentDays), strconv.Itoa(s.Accounts.ActiveRecent)),
				statRow(t.NewAccounts(site.RecentDays), strconv.Itoa(s.Accounts.NewRecent)),
				statRow(t.DisabledAccounts(), strconv.Itoa(s.Accounts.Disabled)),
				statRow(t.Guests(), strconv.Itoa(s.Guests)),
				statRow(t.CameraBoards(), strconv.Itoa(s.Boards.Camera)),
				statRow(t.UsedBoards(site.RecentDays), strconv.Itoa(s.Boards.UsedRecent)),
			),
			h.Dl{Class: list}.With(
				statRow(t.RunningGames(), strconv.Itoa(s.Games.Running)),
				statRow(t.CompletedGames(site.RecentDays), strconv.Itoa(s.Games.CompletedRecent)),
				statRow(t.AbortedGames(), strconv.Itoa(s.Games.Aborted)),
				statRow(t.CompletedOfMode("X01"), strconv.Itoa(s.Games.CompletedByMode[game.ModeX01])),
				statRow(t.CompletedOfMode(t.TargetTraining()), strconv.Itoa(s.Games.CompletedByMode[game.ModeSegmentTraining])),
				statRow(t.CompletedOfMode(t.Cricket()), strconv.Itoa(s.Games.CompletedByMode[game.ModeCricket])),
				statRow(t.RunningCompletedTournaments(), strconv.Itoa(s.Tournaments.Running)+" / "+strconv.Itoa(s.Tournaments.Completed)),
				statRow(t.CameraDarts(), countWithShare(ctx, s.Darts.Camera, s.Darts.Recent)),
			),
		),
	)
}

func adminToggle(name string, enabled bool, label string) h.Div {
	return h.Div{}.With(
		h.Input{Type: h.InputHidden, Name: name, Value: new(strconv.FormatBool(!enabled))},
		h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: label},
	)
}

func adminRegistration(t Texts, model AdminModel) h.Section {
	state, action := t.RegistrationIsClosed(), t.OpenRegistration()
	if model.Registration {
		state, action = t.RegistrationIsOpen(), t.CloseRegistration()
	}
	captcha, captchaAction := t.CaptchaOff(), t.TurnCaptchaOn()
	switch {
	case model.Captcha:
		captcha, captchaAction = t.CaptchaOn(), t.TurnCaptchaOff()
	case model.CaptchaConfigured:
		captcha = t.CaptchaTurnedOff()
	}
	return panelSection("").With(
		sectionTitle(t.RegistrationTitle()),
		h.Form{Method: h.MethodPost, Action: "/admin/registration", Class: "flex flex-col gap-3"}.With(
			h.P{Class: "text-white/80", Text: state},
			adminToggle("open", model.Registration, action),
		),
		h.Form{Method: h.MethodPost, Action: "/admin/captcha", Class: "mt-4 flex flex-col gap-3"}.With(
			h.P{Class: hintClass, Text: captcha},
			m.If(model.CaptchaConfigured, adminToggle("on", model.Captcha, captchaAction)),
		),
	)
}

func adminList(t Texts, admins []account.Account) h.Section {
	return panelSection("").With(
		sectionTitle(t.AdminsTitle()),
		h.P{Class: hintClass, Text: t.AdminsHint()},
		h.Ul{Class: "mt-2 divide-y divide-white/10"}.With(
			m.For(admins, func(a account.Account) h.Li {
				row := h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
					h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: a.Username},
				)
				if len(admins) == 1 {
					return row // The last admin cannot give up the role.
				}
				return row.With(h.Form{
					Method: h.MethodPost, Action: "/admin/admins", Data: h.Data{"confirm": t.RemoveAdminConfirm(a.Username)},
				}.With(
					h.Input{Type: h.InputHidden, Name: "username", Value: &a.Username},
					h.Input{Type: h.InputHidden, Name: "admin", Value: new("false")},
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.RemoveAdmin()},
				))
			}),
		),
		h.Form{Method: h.MethodPost, Action: "/admin/admins", Class: "mt-2 flex gap-2"}.With(
			h.Input{Type: h.InputHidden, Name: "admin", Value: new("true")},
			h.Input{
				Type: h.InputText, Name: "username", Class: inputClass, Placeholder: t.Username(),
				Autocapitalize: "none", Required: true, Aria: &h.Aria{Label: t.Username()},
			},
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, "shrink-0"), Text: t.MakeAdmin()},
		),
	)
}

func adminAccounts(ctx context.Context, model AdminModel) h.Div {
	t := T(ctx)
	return h.Div{ID: "accounts"}.With(panelSection("").With(
		sectionTitle(t.AccountsTitle()),
		h.P{Class: hintClass, Text: t.AccountsHint(service.MaxAccountsShown)},
		h.Form{Method: h.MethodGet, Action: "/admin#accounts", Class: "mt-2 flex gap-2"}.With(
			h.Input{
				Type: h.InputSearch, Name: "q", Value: &model.Search, Class: inputClass, Placeholder: t.SearchAccounts(),
				Autocapitalize: "none", Aria: &h.Aria{Label: t.SearchAccounts()},
			},
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, "shrink-0"), Text: t.Search()},
		),
		m.If(len(model.Accounts) == 0, h.P{Class: "mt-3 text-white/60", Text: t.NoAccounts()}),
		h.Ul{Class: "mt-2 divide-y divide-white/10"}.With(
			m.For(model.Accounts, func(a account.Account) h.Li {
				seen := t.NeverSeen()
				if a.LastSeenAt != nil {
					seen = t.LastSeen(t.Date(*a.LastSeenAt))
				}
				row := h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
					h.Div{Class: "min-w-0"}.With(
						h.Div{Class: "flex flex-wrap items-center gap-2"}.With(
							h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: a.Username},
							m.If(a.Admin, statusBadge(t.AdminBadge(), "bg-board-green/25 text-emerald-300")),
							m.If(a.Disabled, statusBadge(t.DisabledBadge(), "bg-board-red/25 text-red-300")),
						),
						m.If(a.Email != "", h.P{Class: "truncate text-sm text-white/70", Text: a.Email}),
						h.P{Class: hintClass, Text: t.Registered(t.Date(a.CreatedAt)) + " · " + seen},
					),
				)
				if a.Admin {
					return row // Admins cannot be disabled or deleted here.
				}
				return row.With(accountActions(t, a, model.Search))
			}),
		),
		m.If(model.MoreAccounts, h.P{Class: h.Classes(hintClass, "mt-2"), Text: t.MoreAccounts(service.MaxAccountsShown)}),
	))
}

func accountActions(t Texts, a account.Account, search string) h.Div {
	base := "/admin/accounts/" + strconv.FormatInt(a.ID, 10)
	query := h.Input{Type: h.InputHidden, Name: "q", Value: &search}
	action := t.DisableAccount()
	if a.Disabled {
		action = t.EnableAccount()
	}
	return h.Div{Class: "flex gap-2"}.With(
		h.Form{Method: h.MethodPost, Action: base + "/disabled"}.With(
			query,
			h.Input{Type: h.InputHidden, Name: "disabled", Value: new(strconv.FormatBool(!a.Disabled))},
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: action},
		),
		h.Form{Method: h.MethodPost, Action: base + "/delete", Data: h.Data{"confirm": t.DeleteOtherAccountConfirm(a.Username)}}.With(
			query,
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.Delete()},
		),
	)
}
