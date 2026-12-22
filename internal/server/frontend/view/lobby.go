package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/board"
	"github.com/sj14/darts-o-mat/internal/server/domain/bot"
	"github.com/sj14/darts-o-mat/internal/server/domain/game"
	"github.com/sj14/darts-o-mat/internal/server/domain/tournament"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

// lobbyPanel is the lobby of a game or tournament: who is in and who is invited, with a
// board each; for the players in it, adding the account's players (or a new guest),
// inviting friends and starting. Plain forms that go back to the page; the others see the
// change live.
func lobbyPanel(ctx context.Context, model lobbyModel) m.Component {
	t := T(ctx)
	var invitation m.Component = m.Fragment()
	if model.invited {
		inviteLabel := t.InvitedToGame()
		if model.tournament {
			inviteLabel = t.InvitedToTournament()
		}
		invitation = h.Div{
			Class: "mb-4 flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-board-green/40 bg-board-green/15 px-4 py-3",
		}.With(
			h.Span{Class: "font-semibold", Text: inviteLabel},
			answerInvitation(t, model.base, model.boards, model.BoardOnly),
		)
	}
	var hint m.Component = m.Fragment()
	if model.Open() {
		hint = m.Fragment(
			h.P{Class: "text-white/70", Text: t.StartsWhenFull()},
			m.If(!model.Full(len(model.seats)), h.P{Class: "font-semibold text-amber-300", Text: t.WaitingForSeats(model.Seats - len(model.seats))}),
		)
	} else if model.canPlay {
		hint = h.P{Class: "text-white/70", Text: t.LobbyHint()}
	}
	var addPlayers m.Component = m.Fragment()
	if model.canPlay && model.choices != nil {
		addPlayers = lobbyAdd(t, model)
	}
	var start m.Component = m.Fragment()
	if model.canPlay && !model.Open() {
		startLabel := t.StartGame()
		if model.tournament {
			startLabel = t.StartTournament()
		}
		var reason m.Component = m.Fragment()
		if !model.canStart {
			reason = h.P{Class: hintClass, Text: t.ErrNotReady()}
		} else if !model.startable() {
			reason = h.P{Class: hintClass, Text: t.ErrTournamentPlayers(tournament.MinPlayers, tournament.MaxPlayers)}
		}
		start = h.Form{
			Method: h.MethodPost,
			Action: model.url("/start"),
			Class:  "flex flex-col items-start border-t border-white/10 pt-4",
		}.With(
			h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnAccent, btnLarge), Disabled: !model.startable(), Text: startLabel},
			reason,
		)
	}
	return m.Fragment(
		invitation,
		panelSection("flex flex-col gap-4").With(
			hint,
			h.Ul{Class: "divide-y divide-white/10"}.With(
				m.For(model.seats, func(s lobbySeat) m.Component {
					return lobbySeatRow(ctx, model, s)
				}),
			),
			addPlayers,
			start,
		),
	)
}

// lobbySeatRow is a player of the lobby: their name and board, whether they are invited,
// and for the viewer's own the board to choose and taking them out. Who is in needs no
// mark: everyone in the list is, unless invited.
func lobbySeatRow(ctx context.Context, model lobbyModel, s lobbySeat) m.Component {
	t := T(ctx)
	var playerTag m.Component = m.Fragment()
	if s.botSpreadUM > 0 {
		playerTag = h.Span{
			Class: "font-sans text-sm font-normal text-white/50",
			Text:  t.BotMark(spreadMM(t, s.botSpreadUM), botStrength(t, model.mode, s.botSpreadUM)),
		}
	} else if s.player.IsGuest() {
		playerTag = h.Span{Class: "font-sans text-sm font-normal text-white/50", Text: t.GuestMark()}
	}
	var boardName m.Component = m.Fragment()
	if s.board != "" && !(s.mine && model.canPlay && len(model.boards) > 0) {
		boardName = h.Span{Class: "ml-1 font-sans text-sm font-normal text-white/50", Text: "📷 " + s.board}
	}
	var boardForm m.Component = m.Fragment()
	if s.mine && !s.pending && s.botSpreadUM == 0 && model.canPlay && len(model.boards) > 0 {
		// Choosing saves at once: htmx posts it and swaps in the lobby of the answer (the
		// page); without JavaScript the button does.
		boardForm = h.Form{
			Method: h.MethodPost,
			Action: model.url("/players/" + strconv.FormatInt(s.player.ID, 10) + "/board"),
			Class:  "flex items-center gap-1",
			Ext: htmx.Attrs{
				Post:    model.url("/players/" + strconv.FormatInt(s.player.ID, 10) + "/board"),
				Trigger: "change",
				Target:  model.target,
				Select:  model.target,
				Swap:    htmx.OuterHTML,
			},
		}.With(
			seatBoardSelect(t, model.boards, s.boardID, model.BoardOnly),
			h.Noscript{}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.Save()},
			),
		)
	}
	var actions m.Component = m.Fragment()
	if s.pending {
		var withdraw m.Component = m.Fragment()
		if model.canPlay {
			withdraw = h.Form{Method: h.MethodPost, Action: model.url("/invitations/" + strconv.FormatInt(s.player.ID, 10) + "/withdraw")}.With(
				seatRemoveButton(t.Uninvite()),
			)
		}
		actions = m.Fragment(
			h.Span{Class: "animate-pulse rounded-full bg-amber-400/20 px-3 py-1 text-sm text-amber-300", Text: t.Invited()},
			withdraw,
		)
	} else if s.mine && model.canPlay {
		// Taking out the viewer's last player is leaving: it asks like the button to leave.
		var data h.Data
		if model.lastOfMine(s) {
			data = h.Data{"confirm": model.leaveConfirm}
		}
		actions = h.Form{Method: h.MethodPost, Action: model.url("/players/" + strconv.FormatInt(s.player.ID, 10) + "/remove"), Data: data}.With(
			seatRemoveButton(t.RemoveFromLobby()),
		)
	}
	return h.Li{Class: "flex flex-wrap items-center gap-x-3 gap-y-2 py-3"}.With(
		h.Span{
			Class: h.Classes("min-w-0 flex-1 font-display text-2xl font-semibold", h.ClassIf(s.pending, "text-white/50")),
		}.With(
			h.Text(displayName(ctx, s.player)),
			playerTag,
			boardName,
		),
		boardForm,
		actions,
	)
}

// seatRemoveButton is the ✕ at the end of a seat that takes the player out or withdraws
// the invitation; label says which.
func seatRemoveButton(label string) m.Component {
	return h.Button{
		Type:  h.ButtonSubmit,
		Class: "rounded-full px-2 py-1 text-white/40 transition hover:bg-board-red/30 hover:text-red-300",
		Title: label,
		Aria:  &h.Aria{Label: label},
		Text:  "✕",
	}
}

// seatBoardSelect is boardSelect with the seat's board selected.
func seatBoardSelect(t Texts, boards []board.Board, selected *int64, required bool) m.Component {
	return h.Label{Class: "flex items-center gap-2 text-sm text-white/70"}.With(
		h.Text("📷"),
		h.Span{Class: "sr-only", Text: t.Board()},
		h.Select{Name: "board_id", Class: h.Classes(inputClass, "w-auto! py-1!")}.With(
			m.If(!required, h.Option{Value: new(""), Text: t.NoBoard()}),
			m.For(boards, func(b board.Board) h.Option {
				return h.Option{Value: new(strconv.FormatInt(b.ID, 10)), Selected: selected != nil && *selected == b.ID, Text: b.Name}
			}),
		),
	)
}

// lobbyAdd adds the account's players, a new guest or a bot (on the board of its other
// players, changed at the seat), or invites a friend: a labeled field each with its button,
// two per row where there is room.
func lobbyAdd(t Texts, model lobbyModel) m.Component {
	if !model.Open() || !model.Full(len(model.seats)) {
		var addPlayer m.Component = m.Fragment()
		if len(model.choices.Players) > 0 {
			var playerOptions []m.Component
			for _, p := range model.choices.Players {
				playerOptions = append(playerOptions, h.Option{Value: new(strconv.FormatInt(p.ID, 10)), Text: p.Name})
			}
			addPlayer = lobbyAddForm(t.Players(), model.url("/players"), t.Add(), h.Select{Name: "player_id", Class: h.Classes(inputClass, "h-full")}.With(playerOptions...))
		}
		var invite m.Component = m.Fragment()
		if len(model.choices.Friends) > 0 {
			var friendOptions []m.Component
			for _, f := range model.choices.Friends {
				friendOptions = append(friendOptions, h.Option{Value: new(f.Username), Text: friendChoiceLabel(t, f)})
			}
			invite = lobbyAddForm(t.InviteFriends(), model.url("/invitations"), t.Invite(), h.Select{Name: "username", Class: h.Classes(inputClass, "h-full")}.With(friendOptions...))
		} else if !model.choices.HasFriends {
			invite = h.Div{}.With(
				h.Span{Class: labelClass, Text: t.InviteFriends()},
				h.P{Class: "text-sm text-white/50"}.With(
					h.Text(t.NoFriendsBefore()),
					h.A{Href: "/friends", Class: linkClass, Text: t.NavFriends()},
					h.Text(t.NoFriendsAfter()),
				),
			)
		}
		return h.Div{Class: "grid gap-4 border-t border-white/10 pt-4 sm:grid-cols-2"}.With(
			addPlayer,
			lobbyAddForm(t.NewGuest(), model.url("/players"), t.Add(), h.Input{
				Type:        h.InputText,
				Name:        "name",
				Required:    true,
				Class:       h.Classes(inputClass, "h-full"),
				Placeholder: t.GuestName(),
			}),
			invite,
			botAdd(t, model),
		)
	}
	return m.Fragment()
}

// lobbyAddForm is a form of lobbyAdd: the label above the field (the children) and the
// button next to it.
func lobbyAddForm(label, action, button string, field m.Component) m.Component {
	return h.Form{Method: h.MethodPost, Action: action, Class: "flex items-end gap-2"}.With(
		h.Label{Class: "flex min-w-0 flex-1 flex-col"}.With(
			h.Span{Class: labelClass, Text: label},
			h.Span{Class: lobbyFieldClass}.With(field),
		),
		h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, "shrink-0"), Text: button},
	)
}

// botAdd adds a bot with the strength chosen on a slider, laid out like lobbyAddForm: the
// spread of its darts on a log scale from the weakest to the strongest, starting at the one
// the viewer's bot last played the mode with. The strength it
// plays shows next to the label and follows the slider live (htmx asks the server, which
// owns the table), one request at a time and then the latest position (hx-sync), so it
// follows while dragging and ends at the right value. The form sends the slider's position
// and keeps it when the lobby is swapped in live (hx-preserve). autocomplete="off": the
// browser would restore the slider's old position on a reload or Back, but not the value
// shown next to it.
func botAdd(t Texts, model lobbyModel) m.Component {
	if !model.bots {
		return m.Fragment()
	}
	return h.Form{
		ID:     "bot-add",
		Method: h.MethodPost,
		Action: model.url("/bots"),
		Class:  "flex items-end gap-2",
		Ext:    htmx.Attrs{Preserve: "true"},
	}.With(
		h.Label{Class: "flex min-w-0 flex-1 flex-col", For: "bot-strength"}.With(
			h.Span{Class: h.Classes(labelClass, "flex flex-wrap items-baseline justify-between gap-x-2")}.With(
				h.Text(t.Bot()),
				h.Output{
					ID:    "bot-strength-value",
					For:   "bot-strength",
					Class: "font-number text-sm font-normal normal-case tracking-normal text-white",
					Aria:  &h.Aria{Live: "polite"},
				}.With(
					BotStrengthValue(model.mode, bot.Position(model.botSpreadUM)),
				),
			),
			h.Span{Class: lobbyFieldClass}.With(
				h.Input{
					Type:         h.InputRange,
					ID:           "bot-strength",
					Name:         "position",
					Min:          "0",
					Max:          strconv.Itoa(bot.SliderSteps),
					Step:         "1",
					Autocomplete: "off",
					Value:        new(strconv.Itoa(bot.Position(model.botSpreadUM))),
					Class:        "slider w-full text-emerald-300",
					Aria:         &h.Aria{Label: t.BotStrength()},
					Ext: htmx.Attrs{
						Get:     "/bots/strength?mode=" + string(model.mode),
						Trigger: "input changed",
						Sync:    "this:queue last",
						Target:  "#bot-strength-value",
						Swap:    htmx.InnerHTML,
					},
				},
			),
		),
		h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, "shrink-0"), Text: t.Add()},
	)
}

// BotStrengthValue is what a bot at the slider's position plays in the mode, with its
// spread: "12.5 mm ≈ 63 average". The lobby shows it and htmx swaps in the answer to the
// slider's changes.
func BotStrengthValue(mode game.Mode, position int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return h.Text(botSliderValue(T(ctx), mode, position))
	})
}
