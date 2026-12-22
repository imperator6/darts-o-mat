package camui

import (
	"context"
	"strconv"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type TraceModel struct {
	Event   EventModel
	Cameras []TraceCamera
}

// TraceCamera is a camera's detection computed again, as the trace page tells it.
type TraceCamera struct {
	Index, Changed, Pieces, Seed, Area, TipEnd int
	Name                                       string
	Found, Retried                             bool
	Elongation                                 float64
	Err                                        string
}

// TracePage shows how each camera detected a dart, step by step, on its frame and
// enlarged around the tip.
func TracePage(model TraceModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var legend []m.Component
		for _, l := range traceLegend(t) {
			legend = append(legend, h.Li{Class: "flex items-center gap-1.5"}.With(
				h.Span{Class: "inline-block size-3 rounded-sm", Style: &h.Style{BackgroundColor: l.Color}},
				h.Text(l.Text),
			))
		}
		var cameras []m.Component
		for _, c := range model.Cameras {
			cameras = append(cameras, traceCamera(t, model.Event.ID, c))
		}
		return layout(ctx, t.TraceTitle(), model.Event.BoardID,
			h.H1{Class: "mb-2 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream"}.With(
				h.Text(t.TraceTitle()+": "),
				h.Span{Class: "text-white/40", Text: model.Event.Time},
				h.Text(" "+model.Event.Label),
			),
			h.P{Class: "mb-4 max-w-3xl text-white/60", Text: t.TraceHint()},
			h.Ul{Class: "mb-6 flex flex-wrap gap-x-4 gap-y-1 text-sm"}.With(legend...),
			h.Div{Class: "flex flex-col gap-8"}.With(cameras...),
			h.P{Class: "mt-6"}.With(
				h.A{Href: eventURL(model.Event.ID), Class: linkClass, Text: "← " + t.Back()},
			),
		)
	})
}

func traceCamera(t Texts, id int, c TraceCamera) m.Component {
	var seed m.Component = m.Fragment()
	if c.Seed > 0 {
		seed = h.Li{Text: t.TraceDart(c.Seed, c.Area, t.Number(c.Elongation, 1))}
	}
	var frames m.Component = m.Fragment()
	if c.Changed > 0 || c.Found {
		frame := eventURL(id) + "/trace/" + strconv.Itoa(c.Index)
		// The zoom changes the size with CSS only (radio buttons, like the keypad of the
		// game page); the image keeps its pixels sharp.
		zooms := []m.Component{h.Span{Class: "text-white/50", Text: t.Zoom()}}
		for _, z := range []int{2, 4, 8} {
			zooms = append(zooms, h.Label{Class: "cursor-pointer"}.With(
				h.Input{
					Type:    h.InputRadio,
					Name:    "zoom-" + strconv.Itoa(c.Index),
					Value:   new(strconv.Itoa(z)),
					Checked: z == 4,
					Class:   "peer sr-only",
				},
				h.Span{
					Class: "rounded-lg border border-white/15 px-2 py-0.5 text-white/70 peer-checked:bg-board-cream peer-checked:text-pub-950",
					Text:  strconv.Itoa(z) + "×",
				},
			))
		}
		frames = h.Div{Class: "grid items-start gap-4 lg:grid-cols-[auto_minmax(0,1fr)]"}.With(
			h.Div{Class: "group/zoom"}.With(
				h.Div{Class: "mb-2 flex items-center gap-2 text-sm"}.With(zooms...),
				h.Div{Class: "max-h-[720px] max-w-[min(960px,90vw)] overflow-auto rounded-xl border border-white/10"}.With(
					h.Img{
						Src:   frame + "/zoom.jpg",
						Class: "max-w-none [image-rendering:pixelated] w-[240px] group-has-[[value='4']:checked]/zoom:w-[480px] group-has-[[value='8']:checked]/zoom:w-[960px]",
						Alt:   t.Zoom(),
					},
				),
			),
			h.A{
				Href:   frame + ".jpg",
				Target: "_blank",
				Title:  t.WholeImage(),
			}.With(
				h.Img{
					Src:   frame + ".jpg",
					Class: "w-full rounded-xl border border-white/10",
					Alt:   t.WholeImage(),
				},
			),
		)
	}
	return h.Section{Class: "rounded-3xl border border-white/10 bg-pub-900/80 p-4"}.With(
		h.H2{Class: "mb-2 font-display text-2xl font-extrabold uppercase"}.With(cameraLabel(c.Index, c.Name)),
		h.Ul{Class: "mb-3 text-sm text-white/70"}.With(
			h.Li{Text: t.TraceChanged(c.Changed, c.Pieces)},
			seed,
			m.If(c.Retried, h.Li{Class: "text-amber-300", Text: t.TraceRetried()}),
			m.If(c.Err != "", h.Li{Class: "text-red-300", Text: t.TraceNoDart(c.Err)}),
		),
		frames,
	)
}
