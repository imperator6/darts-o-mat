package view

import (
	"context"
	"fmt"

	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func Friends(user string, list service.FriendList, errMsg, info string) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return pageLayout(ctx, t.NavFriends(), user,
			h.Div{Class: "mx-auto flex max-w-3xl flex-col gap-6"}.With(
				h.Div{}.With(
					pageTitle(t.NavFriends(), t.FriendsHint()),
					errorAlert(errMsg),
					notice(info),
					h.Form{Method: h.MethodPost, Action: "/friends", Class: "flex gap-2"}.With(
						h.Input{
							Type:           h.InputText,
							Name:           "username",
							Class:          inputClass,
							Placeholder:    t.Username(),
							Aria:           &h.Aria{Label: t.Username()},
							Autocapitalize: "none",
							Required:       true,
						},
						h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, "shrink-0"), Text: t.SendRequest()},
					),
				),

				m.If(len(list.Incoming) > 0,
					panelSection("border-sky-400/50 [--glow-color:var(--color-sky-400)] animate-glow").With(
						sectionTitle(t.RequestsToYou()),
						friendRows(t, list.Incoming,
							friendAction{"accept", t.AcceptRequest(), btnPrimary},
							friendAction{"remove", t.DeclineRequest(), btnDanger},
						),
					),
				),

				h.Div{
					ID: "friend-list",
					Ext: htmx.Attrs{
						Get:     "/friends",
						Trigger: "every 30s",
						Target:  "this",
						Select:  "#friend-list",
						Swap:    htmx.OuterHTML,
					},
				}.With(
					panelSection("").With(
						sectionTitle(t.YourFriends()),
						m.If(len(list.Friends) == 0, h.P{Class: "text-white/50", Text: t.NoFriendsYet()}),
						m.If(len(list.Friends) > 0,
							friendRows(t, list.Friends, friendAction{"remove", t.Remove(), btnDanger}),
						),
					),
				),

				m.If(len(list.Outgoing) > 0,
					panelSection("").With(
						sectionTitle(t.SentRequests()),
						friendRows(t, list.Outgoing, friendAction{"remove", t.WithdrawRequest(), btnSecondary}),
					),
				),
			),
		)
	})
}

type friendAction struct{ path, label, class string }

func friendRows(t Texts, friends []service.Friend, actions ...friendAction) h.Ul {
	return h.Ul{Class: "divide-y divide-white/10"}.With(
		m.For(friends, func(f service.Friend) h.Li {
			return friendItem(t, f, actions...)
		}),
	)
}

func friendItem(t Texts, f service.Friend, actions ...friendAction) h.Li {
	return h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
		h.Span{}.With(
			h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: f.Name},
			m.If(f.Name != f.Username, m.Fragment(h.Text(" "), h.Span{Class: "text-white/40", Text: "@" + f.Username})),
			m.If(f.Presence != "", m.Fragment(h.Text(" "), presenceBadge(t, f.Presence))),
		),
		h.Span{Class: "flex gap-2"}.With(
			m.For(actions, func(a friendAction) h.Form {
				path := fmt.Sprintf("/friends/%d/%s", f.AccountID, a.path)
				return h.Form{Method: h.MethodPost, Action: path}.With(
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(a.class, btnSmall), Text: a.label},
				)
			}),
		),
	)
}

func presenceBadge(t Texts, p service.Presence) m.Component {
	colors := "bg-white/10 text-white/50"
	switch p {
	case service.PresencePlaying:
		colors = "bg-amber-400/20 text-amber-300"
	case service.PresenceOnline:
		colors = "bg-board-green/25 text-emerald-300"
	}
	return statusBadge(presenceText(t, p), colors)
}
