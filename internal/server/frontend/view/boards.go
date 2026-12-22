package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/service"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// NewBoardToken is shown once, right after it was created.
type NewBoardToken struct {
	BoardName string
	Token     string
	Server    string // URL of this server, as the camera has to reach it
}

func Boards(user string, boards []service.BoardView, errMsg string, newToken *NewBoardToken) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		content := h.Div{Class: "mx-auto max-w-3xl"}.With(
			pageTitle(t.NavBoards(), t.BoardsHint()),
			errorAlert(errMsg),
		)
		if newToken != nil {
			content = content.With(h.Div{Class: "mb-6 rounded-3xl border border-board-green/50 bg-board-green/10 p-5", Role: "status"}.With(
				h.Div{Class: "font-display text-2xl font-extrabold uppercase text-emerald-300", Text: t.CameraTokenFor(newToken.BoardName)},
				h.P{Class: "mt-2", Text: t.TokenShownOnce()},
				h.Dl{Class: "mt-3 grid gap-2 rounded-xl bg-pub-950 p-3 text-sm sm:grid-cols-[auto_1fr]"}.With(
					h.Dt{Class: "text-white/60", Text: t.Server()},
					h.Dd{Class: "break-all font-mono text-emerald-200", Text: newToken.Server},
					h.Dt{Class: "text-white/60", Text: t.CameraToken()},
					h.Dd{Class: "break-all font-mono text-emerald-200", Text: newToken.Token},
				),
				h.P{Class: "mt-3 text-sm text-white/60", Text: t.CalibrationHint() + " "}.With(
					h.A{Href: t.ProjectPageURL() + "#camera", Class: linkClass, Target: "_blank", Rel: "noopener", Text: t.DownloadCam()},
				),
			))
		}
		panel := panelSection("")
		if len(boards) > 0 {
			panel = panel.With(h.Ul{Class: "mb-4 divide-y divide-white/10"}.With(m.For(boards, func(b service.BoardView) h.Li {
				base := "/boards/" + strconv.FormatInt(b.ID, 10)
				action := t.CreateCameraToken()
				if b.HasToken {
					action = t.NewCameraToken()
				}
				return h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
					h.Span{Class: "flex items-center gap-3"}.With(
						h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: "📷 " + b.Name},
						m.If(b.HasToken, statusBadge(t.CameraTokenActive(), "bg-board-green/25 text-emerald-300")),
					),
					h.Span{Class: "flex gap-2"}.With(
						h.Form{Method: h.MethodPost, Action: base + "/token"}.With(
							h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: action},
						),
						h.Form{Method: h.MethodPost, Action: base + "/delete"}.With(
							h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.Delete()},
						),
					),
				)
			})))
		}
		panel = panel.With(h.Form{Method: h.MethodPost, Action: "/boards", Class: "flex gap-2"}.With(
			h.Input{Type: h.InputText, Name: "name", Class: inputClass, Placeholder: t.BoardNameExample(), Required: true, Aria: &h.Aria{Label: t.BoardName()}},
			h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Add()},
		))
		return pageLayout(ctx, t.NavBoards(), user, content.With(panel))
	})
}
