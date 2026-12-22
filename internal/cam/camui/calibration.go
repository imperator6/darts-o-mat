package camui

import (
	"context"
	"image"
	"strconv"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type CalibrateModel struct {
	Name      string
	BoardID   int
	Auto      bool // the first click is the one on the double of the 20, not a wire crossing
	Points    int  // clicked so far
	MinPoints int
	Target    *[2]uint8 // the next point to click, nil when all were offered
	Bounds    image.Rectangle
	Error     string
}

type CheckModel struct {
	Name                       string
	BoardID                    int
	Error                      string
	Matches                    int
	RMS                        float64
	Good, Fair, Poor, Outliers int
	Found, Searched            int  // features found in the image and searched for
	Wrong                      bool // too few features found: the grid doesn't fit
}

// clickImage is the camera image to click on: the click goes to the server as the position
// in the image's own pixels (click.x, click.y), whatever size the image is shown in. They
// are worked out from the click and the image's position on the page rather than taken from
// an image input, which in some web views gets them wrong with a scrolled or resized page.
// The image has its full size, so the form scrolls instead.
func clickImage(t Texts, action, src string, bounds image.Rectangle) m.Component {
	return h.Form{
		ID:     "frame",
		Method: h.MethodPost,
		Action: action,
		Class:  "scroll-mt-48 overflow-auto rounded-2xl border border-white/10",
	}.With(
		h.Input{Type: h.InputHidden, Name: "click.x"},
		h.Input{Type: h.InputHidden, Name: "click.y"},
		h.Img{
			Src:    src,
			Width:  new(uint(bounds.Dx())),
			Height: new(uint(bounds.Dy())),
			Class:  "max-w-none cursor-crosshair",
			Alt:    t.ClickImage(),
		},
	)
}

func Calibrate(model CalibrateModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var instructions m.Component
		if model.Auto {
			// One click on the double of the 20 is enough, the rest is found (vision.AutoCalibrate).
			instructions = m.Fragment(
				h.Div{Class: stickyBar}.With(
					h.Div{Class: "mb-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3"}.With(
						h.Div{Class: "font-semibold", Text: t.AutoTap()},
						h.Div{Class: "text-sm text-white/60", Text: t.AutoTapHint()},
					),
					h.Div{Class: "flex flex-wrap gap-2"}.With(
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/manual")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.ByHand()},
						),
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.StartOver()},
						),
						h.A{Href: boardURL(model.BoardID), Class: btnSecondary, Text: t.Cancel()},
					),
				),
				clickImage(t, camURL(model.Name, "/auto"), camURL(model.Name, "/clicked.jpg?n=0"), model.Bounds),
			)
		} else {
			var target m.Component
			if model.Target != nil {
				target = m.Fragment(
					h.Div{Class: "font-semibold"}.With(
						h.Text(t.ClickBefore()+" "),
						h.Span{
							Class: "rounded-md bg-board-cream px-2 font-display text-xl font-extrabold text-pub-950",
							Text:  strconv.Itoa(int(model.Target[0])),
						},
						h.Text(" "+t.And()+" "),
						h.Span{
							Class: "rounded-md bg-board-cream px-2 font-display text-xl font-extrabold text-pub-950",
							Text:  strconv.Itoa(int(model.Target[1])),
						},
						h.Text(" "+t.ClickAfter()),
					),
					h.Div{Class: "text-sm text-white/60", Text: t.ClickHint()},
				)
			} else {
				target = h.Div{Class: "font-semibold", Text: t.AllPointsDone()}
			}
			var skip m.Component = m.Fragment()
			if model.Target != nil {
				skip = h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/skip")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.Skip()},
				)
			}
			instructions = m.Fragment(
				h.Div{Class: stickyBar}.With(
					h.Div{Class: "mb-3 rounded-2xl border border-sky-400/50 bg-sky-400/10 px-4 py-3"}.With(
						target,
						h.Div{Class: "mt-1 text-sm text-white/60", Text: t.PointsSet(model.Points, model.MinPoints)},
					),
					h.Div{Class: "flex flex-wrap gap-2"}.With(
						skip,
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/finish")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Disabled: model.Points < model.MinPoints, Text: t.FinishCalibration()},
						),
						h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
							h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.StartOver()},
						),
						h.A{Href: boardURL(model.BoardID), Class: btnSecondary, Text: t.Cancel()},
					),
				),
				clickImage(t, camURL(model.Name, "/point"), camURL(model.Name, "/clicked.jpg?n="+strconv.Itoa(model.Points)), model.Bounds),
			)
		}
		return layout(ctx, t.CalibrateTitle(model.Name), model.BoardID,
			title(t.CalibrateHeading(model.Name)),
			errorAlert(model.Error),
			instructions,
		)
	})
}

func Check(model CheckModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var result m.Component
		if model.Error != "" {
			result = errorAlert(model.Error)
		} else {
			var warning m.Component = m.Fragment()
			if model.Wrong {
				warning = h.Div{
					Class: "mb-4 max-w-3xl rounded-2xl border border-board-red/50 bg-board-red/15 px-4 py-3 text-red-200",
					Role:  "alert",
				}.With(
					h.P{Class: "mb-3"}.With(
						h.Strong{Text: t.GridWrongTitle()},
						h.Text(" "+t.GridWrong(model.Found, model.Searched)),
						h.Text(" "+t.GridWrongHint()),
					),
					h.Form{Method: h.MethodPost, Action: camURL(model.Name, "/start")}.With(
						h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Recalibrate()},
					),
				)
			}
			result = m.Fragment(
				warning,
				h.P{Class: "mb-4 max-w-3xl text-white/70", Text: t.CheckExplanation()},
				h.Div{Class: "mb-4 flex flex-wrap items-center gap-3"}.With(
					h.Span{}.With(
						badge(strconv.Itoa(model.Good), "bg-board-green/25 text-emerald-300"),
						h.Text(" ≤ 1 px"),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Fair), "bg-amber-400/20 text-amber-300"),
						h.Text(" ≤ 2 px"),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Poor), "bg-board-red/25 text-red-300"),
						h.Text(" "+t.FurtherOff()),
					),
					h.Span{}.With(
						badge(strconv.Itoa(model.Outliers), "bg-board-red/25 text-red-300"),
						h.Text(" "+t.Discarded()),
					),
					h.Span{Class: "text-white/50", Text: t.MeanDeviation(t.Number(model.RMS, 2))},
				),
				h.P{Class: "mb-4 text-sm text-white/50", Text: t.OnlyACheck()},
				h.Div{Class: "overflow-auto rounded-2xl border border-white/10"}.With(
					h.Img{Src: camURL(model.Name, "/features.jpg"), Class: "max-w-none", Alt: t.FoundFeatures()},
				),
			)
		}
		return layout(ctx, t.CheckTitle(model.Name), model.BoardID,
			title(t.CheckHeading(model.Name)),
			result,
			backLink(t, boardURL(model.BoardID)),
		)
	})
}
