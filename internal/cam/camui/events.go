package camui

import (
	"context"
	"math"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/common/dartboard"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/svg"
)

type EventModel struct {
	ID      int
	BoardID int
	Time    string
	Takeout bool
	Label   string          // the scored dart
	Board   dartboard.Point // fused position in mm
	Located bool            // whether the cameras found the dart's position (see vision.Event)
	Cameras []CameraPoint   // the cameras that found the dart
	// AllCameras lists every camera, for the images.
	AllCameras []CameraPoint
	// Game is the game the server entered it in, ReportErr why it didn't. While Sending
	// the server hasn't answered yet, ReportErr is then why the last try failed.
	Game      int64
	ReportErr string
	Sending   bool
}

type CameraPoint struct {
	Index int
	Name  string
	Board dartboard.Point
	Label string
	// Radial and Tangential are the camera's resolution at the dart (px/mm), Hidden
	// that it may not see the tip (see vision.Tip).
	Radial, Tangential float64
	Hidden             bool
}

func eventURL(id int) string {
	return "/event/" + strconv.Itoa(id)
}

func cameraLabel(index int, name string) m.Component {
	return m.Fragment(
		h.Span{Style: &h.Style{Color: cameraColor(index)}, Text: "●"},
		h.Text(" "+name),
	)
}

// eventList is the list of the latest detections, newest first.
func eventList(t Texts, events []EventModel) m.Component {
	if len(events) == 0 {
		return h.P{Class: "text-white/50", Text: t.NoEvents()}
	} else {
		var items []m.Component
		for _, e := range events {
			var linkText m.Component
			if e.Takeout {
				linkText = h.Span{Class: "text-white/50", Text: t.DartsPulledOut()}
			} else {
				linkText = h.Span{}.With(
					h.Span{Class: "font-display text-2xl font-extrabold", Text: e.Label},
					h.Text(" "),
					h.Span{Class: "text-sm text-white/40", Text: t.NCameras(len(e.Cameras))},
				)
			}
			items = append(items, h.Li{}.With(
				h.A{
					Href:  eventURL(e.ID),
					Class: "flex flex-wrap items-center justify-between gap-2 rounded-2xl px-3 py-2 transition hover:bg-white/5",
				}.With(
					h.Span{Class: "tabular-nums text-white/50", Text: e.Time},
					linkText,
					reportResult(t, e),
				),
			))
		}
		return h.Ul{Class: "flex flex-col gap-1"}.With(items...)
	}
}

// reportResult shows what the server did with a detection.
func reportResult(t Texts, e EventModel) m.Component {
	if e.Sending && e.ReportErr != "" {
		return h.Span{Class: "text-sm text-amber-300", Text: t.Resending(e.ReportErr)}
	} else if e.Sending {
		return h.Span{Class: "text-sm text-white/50", Text: t.Sending()}
	} else if e.ReportErr != "" {
		return h.Span{Class: "text-sm text-red-300", Text: t.NotReported(e.ReportErr)}
	} else if e.Game != 0 {
		return h.Span{Class: "text-sm text-emerald-300", Text: t.ReportedInGame(strconv.FormatInt(e.Game, 10))}
	}
	return m.Fragment()
}

func EventPage(model EventModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		heading := model.Label
		if model.Takeout {
			heading = t.DartsPulledOut()
		}
		var trace m.Component = m.Fragment()
		if !model.Takeout {
			// Computed only on request: it costs as much as the detection.
			trace = h.P{Class: "mb-4"}.With(
				h.A{Href: eventURL(model.ID) + "/trace", Class: h.Classes(btnSecondary, btnSmall), Text: "🔍 " + t.TraceTitle()},
			)
		}
		var location m.Component = m.Fragment()
		if !model.Takeout && model.Located {
			var rows []m.Component
			for _, c := range model.Cameras {
				rows = append(rows, h.Tr{}.With(
					h.Td{Class: "py-2"}.With(cameraLabel(c.Index, c.Name)),
					h.Td{Class: "py-2 text-right", Text: t.Number(c.Board.X, 1) + "; " + t.Number(c.Board.Y, 1)},
					h.Td{Class: "py-2 text-right", Text: t.Number(c.Board.Radius(), 1)},
					h.Td{Class: "py-2 text-right", Text: t.Number(c.Radial, 1) + " / " + t.Number(c.Tangential, 1)},
					h.Td{Class: "py-2 pl-3"}.With(
						h.Text(c.Label),
						m.If(c.Hidden, h.Span{Class: "text-white/40", Text: " " + t.Hidden()}),
					),
				))
			}
			location = h.Div{Class: "mb-6 grid items-start gap-6 md:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]"}.With(
				boardSketch(model),
				h.Div{Class: "rounded-3xl border border-white/10 bg-pub-900/80 p-5"}.With(
					h.Table{Class: "w-full text-sm tabular-nums"}.With(
						h.Thead{Class: "text-left text-xs uppercase tracking-wider text-white/50"}.With(
							h.Tr{}.With(
								h.Th{Class: "py-2", Text: t.Camera()},
								h.Th{Class: "py-2 text-right", Text: t.PositionMM()},
								h.Th{Class: "py-2 text-right", Text: t.DistanceToCenter()},
								h.Th{Class: "py-2 text-right", Text: t.Resolution()},
								h.Th{Class: "py-2 pl-3", Text: t.Field()},
							),
						),
						h.Tbody{Class: "divide-y divide-white/5"}.With(
							m.Fragment(rows...),
							h.Tr{Class: "font-bold"}.With(
								h.Td{Class: "py-2", Text: t.Result()},
								h.Td{Class: "py-2 text-right", Text: t.Number(model.Board.X, 1) + "; " + t.Number(model.Board.Y, 1)},
								h.Td{Class: "py-2 text-right", Text: t.Number(model.Board.Radius(), 1)},
								h.Td{},
								h.Td{Class: "py-2 pl-3 text-amber-300", Text: model.Label},
							),
						),
					),
					h.P{Class: "mt-3 text-sm text-white/50", Text: t.EventExplanation()},
				),
			)
		}
		var frames []m.Component
		for _, c := range model.AllCameras {
			frame := eventURL(model.ID) + "/cam/" + strconv.Itoa(c.Index)
			frames = append(frames, h.Div{}.With(
				h.Div{Class: "mb-1 flex items-center justify-between gap-2"}.With(
					h.Span{Class: "font-semibold"}.With(cameraLabel(c.Index, c.Name)),
					h.Span{Class: "flex gap-3 text-sm"}.With(
						h.A{Href: frame + "/before.jpg", Class: linkClass, Text: t.Before()},
						h.A{Href: frame + "/after.jpg", Class: linkClass, Text: t.After()},
					),
				),
				h.Img{
					Src:   frame + ".jpg",
					Class: "w-full rounded-2xl border border-white/10",
					Alt:   t.ImageOf(c.Name),
				},
			))
		}
		return layout(ctx, t.DetectionTitle(), model.BoardID,
			h.H1{Class: "mb-4 font-display text-4xl font-extrabold uppercase tracking-wide text-board-cream sm:text-5xl"}.With(
				h.Span{Class: "text-white/40", Text: model.Time + ": "},
				h.Text(heading),
			),
			trace,
			m.If(!model.Takeout && !model.Located, notice(t.UnlocatedNotice(), "border-white/15 bg-white/5 text-white/70")),
			location,
			h.Div{Class: "grid gap-4 md:grid-cols-3"}.With(frames...),
			backLink(t, boardURL(model.BoardID)),
		)
	})
}

// boardSketch draws the board from the front with the positions seen by each camera
// and the result, zoomed to the area around the dart.
func boardSketch(model EventModel) m.Component {
	size := sketchSize(model)
	stroke := size / 300
	var rings []m.Component
	for _, r := range []float64{dartboard.DoubleOuterRadius, dartboard.DoubleInnerRadius, dartboard.TripleOuterRadius, dartboard.TripleInnerRadius, dartboard.BullRadius, dartboard.BullseyeRadius} {
		rings = append(rings, svg.Circle{CX: "0", CY: "0", R: num(r), Fill: "none", Stroke: "#888", StrokeWidth: num(stroke)})
	}
	var segments []m.Component
	for i := range 20 {
		a := (float64(i) + 0.5) * dartboard.SegmentAngle
		p1, p2 := dartboard.Polar(dartboard.BullRadius, a), dartboard.Polar(dartboard.DoubleOuterRadius, a)
		t := dartboard.Polar(185, float64(i)*dartboard.SegmentAngle)
		segments = append(segments, svg.Line{X1: num(p1.X), Y1: num(-p1.Y), X2: num(p2.X), Y2: num(-p2.Y), Stroke: "#888", StrokeWidth: num(stroke)},
			svg.Text{
				X:                num(t.X),
				Y:                num(-t.Y),
				Fill:             "#ccc",
				FontSize:         "14",
				TextAnchor:       "middle",
				DominantBaseline: "middle",
				Text:             strconv.Itoa(int(dartboard.Segments[i])),
			},
		)
	}
	var points []m.Component
	for _, c := range model.Cameras {
		points = append(points, svg.Circle{CX: num(c.Board.X), CY: num(-c.Board.Y), R: num(stroke * 4), Fill: cameraColor(c.Index)})
	}
	s := stroke * 6
	viewBox := num(model.Board.X-size/2) + " " + num(-model.Board.Y-size/2) + " " + num(size) + " " + num(size)
	return svg.SVG{ViewBox: viewBox, Class: "aspect-square w-full rounded-3xl border border-white/10 bg-pub-900"}.With(
		m.Fragment(rings...),
		m.Fragment(segments...),
		m.Fragment(points...),
		svg.Line{
			X1:          num(model.Board.X - s),
			Y1:          num(-model.Board.Y - s),
			X2:          num(model.Board.X + s),
			Y2:          num(-model.Board.Y + s),
			Stroke:      "#fff",
			StrokeWidth: num(stroke * 1.5),
		},
		svg.Line{
			X1:          num(model.Board.X - s),
			Y1:          num(-model.Board.Y + s),
			X2:          num(model.Board.X + s),
			Y2:          num(-model.Board.Y - s),
			Stroke:      "#fff",
			StrokeWidth: num(stroke * 1.5),
		},
	)
}

// sketchSize is the width of the board area shown, in mm: enough to see the dart's field.
func sketchSize(m EventModel) float64 {
	spread := 0.0
	for _, c := range m.Cameras {
		spread = max(spread, math.Hypot(c.Board.X-m.Board.X, c.Board.Y-m.Board.Y))
	}
	return max(60, 4*spread)
}

var cameraColors = []string{"#ff5a5a", "#4cc3ff", "#ffd23f", "#8bff6b", "#d78bff"}

func cameraColor(i int) string {
	return cameraColors[i%len(cameraColors)]
}

func num(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}
