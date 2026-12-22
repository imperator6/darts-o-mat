package view

import (
	"context"

	"github.com/sj14/darts-o-mat/internal/server/domain/account"
	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/player"
	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

type HomeModel struct {
	Account               account.Account
	Players               []player.Player // the account's own player followed by its guests
	Boards                []service.BoardView
	Games                 []service.GameView
	Invitations           []service.GameView
	Friends               service.FriendList
	Tournaments           []service.TournamentView
	TournamentInvitations []service.TournamentView
	Mode                  game.Mode     // empty until the user picks a mode
	Settings              game.Settings // last settings for the selected mode, see service.NewSettings
	Error                 Alert
}

func Home(model HomeModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		notices := []m.Component{alert(model.Error)}
		if count := len(model.Friends.Incoming); count > 0 {
			notices = append(notices, h.Div{Class: "mb-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-sky-400/40 bg-sky-400/10 px-4 py-3"}.With(
				h.Span{Text: t.FriendRequests(count)},
				h.A{Href: "/friends", Class: h.Classes(btnSecondary, btnSmall), Text: t.Show()},
			))
		}
		if len(model.Invitations) > 0 {
			notices = append(notices, invitations(t.Invitations(), m.For(model.Invitations, func(v service.GameView) h.Li {
				return invitation(t, gameURL(v.Game.ID, ""), modeLabel(t, v.Game.Settings),
					t.WithPlayers(playerNames(ctx, v, v.Game.PlayerIDs())), boardsOfChoices(v.Boards), v.Game.BoardOnly)
			})))
		}
		if len(model.TournamentInvitations) > 0 {
			notices = append(notices, invitations(t.TournamentInvitations(), m.For(model.TournamentInvitations, func(v service.TournamentView) h.Li {
				return invitation(t, tournamentURL(v.Tournament.ID, ""), "🏆 "+formatName(t, v.Tournament.Format),
					modeLabel(t, v.Tournament.Settings)+" · "+t.PlayerCount(len(v.Players)), boardsOfChoices(v.Boards), v.Tournament.BoardOnly)
			})))
		}
		sidebar := h.Div{Class: "flex flex-col gap-6"}.With(HomeFriends(model.Friends.Friends))
		if len(model.Tournaments) > 0 {
			sidebar = sidebar.With(panelSection("").With(sectionTitle(t.Tournaments()), tournamentList(t, model.Tournaments)))
		}
		if len(model.Games) > 0 {
			sidebar = sidebar.With(recentGames(ctx, model.Games))
		}
		return pageLayout(ctx, t.HomeTitle(), model.Account.Username,
			m.Fragment(notices...),
			h.Div{Class: "grid items-start gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]"}.With(newGame(model), sidebar),
		)
	})
}

// HomeFriends refreshes presence independently of the start form.
func HomeFriends(friends []service.Friend) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var list m.Component
		if len(friends) == 0 {
			list = h.P{Class: "text-sm text-white/50", Text: t.NoFriendsBefore()}.With(
				h.A{Href: "/friends", Class: linkClass, Text: t.NavFriends()}, h.Text(t.NoFriendsAfter()),
			)
		} else {
			list = friendRows(t, friendsByPresence(friends))
		}
		return h.Div{ID: "home-friends", Ext: htmx.Attrs{Get: "/home/friends", Trigger: "every 30s", Swap: htmx.OuterHTML}}.With(
			panelSection("").With(
				h.Div{Class: "flex items-baseline justify-between gap-3"}.With(
					sectionTitle(t.NavFriends()),
					h.A{Href: "/friends", Class: h.Classes(linkClass, "text-sm"), Text: t.ManageFriends()},
				),
				list,
			),
		)
	})
}

func invitations(title string, rows m.Component) h.Section {
	return panelSection("mb-6 border-amber-400/50 [--glow-color:var(--color-amber-400)] animate-glow").With(
		sectionTitle(title), h.Ul{Class: "divide-y divide-white/10"}.With(rows),
	)
}

func invitation(t Texts, base, title, detail string, boards []board.Board, required bool) h.Li {
	return h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
		h.Div{}.With(
			h.A{Href: base, Class: "font-display text-2xl font-semibold uppercase hover:text-amber-300", Text: title},
			h.Div{Class: "text-sm text-white/50", Text: detail},
		),
		answerInvitation(t, base, boards, required),
	)
}

func answerInvitation(t Texts, base string, boards []board.Board, required bool) m.Component {
	return h.Div{Class: "flex flex-wrap items-center gap-2"}.With(
		h.Form{Method: h.MethodPost, Action: base + "/accept", Class: "flex items-center gap-2"}.With(
			boardSelect(t, boards, required),
			h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Accept()},
		),
		h.Form{Method: h.MethodPost, Action: base + "/decline"}.With(
			h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.Decline()},
		),
	)
}

func recentGames(ctx context.Context, views []service.GameView) h.Section {
	t := T(ctx)
	return panelSection("").With(
		sectionTitle(t.RecentGames()),
		h.Ul{Class: "-mx-2 flex flex-col gap-1"}.With(m.For(views, func(v service.GameView) h.Li {
			var badge h.Span
			switch {
			case v.Game.Aborted():
				badge = statusBadge(abortedStatus(t, v.Game), "bg-white/10 text-white/50")
			case !v.Started:
				badge = statusBadge(t.StatusWaiting(), "bg-amber-400/20 text-amber-300")
			case progressOf(v).GameOver:
				badge = statusBadge(t.StatusOver(), "bg-board-cream/15 text-board-cream")
			default:
				badge = statusBadge(t.StatusRunning(), "bg-board-green/25 text-emerald-300")
			}
			return h.Li{}.With(
				h.A{Href: gameURL(v.Game.ID, ""), Class: "block rounded-2xl px-3 py-2.5 transition hover:bg-white/5"}.With(
					h.Div{Class: "flex items-center justify-between gap-2"}.With(
						h.Span{Class: "font-display text-xl font-semibold uppercase", Text: modeLabel(t, v.Game.Settings)}, badge,
					),
					h.Div{Class: "text-sm text-white/50", Text: playerNames(ctx, v, v.Game.PlayerIDs())},
				),
			)
		})),
	)
}
