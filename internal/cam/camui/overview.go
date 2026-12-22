package camui

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

type OverviewModel struct {
	boardNav
	Dir    string // of the configuration
	Status camapp.Status
	// Cameras and Events are the board's own.
	Cameras []CameraModel
	Events  []EventModel // newest first
	// Error is why the last action on the board failed, e.g. the fine calibration.
	Error string
	// SlowJPEG is whether a camera's frames are decoded without libjpeg-turbo.
	SlowJPEG bool
}

type CameraModel struct {
	Name        string
	BoardID     int
	DeviceName  string
	DeviceModel string
	Device      string // ID of the device in use
	Open        bool
	Calibrated  bool
	OtherSize   string // the frame size it was calibrated on, if that's not the current one
	Problem     string
	Scale       string // pixels per board millimetre, if calibrated
	Size        string // of its frames, if it is open
	Small       bool   // its frames are much smaller than the wanted size
}

// statusText says what the detection is doing.
func statusText(t Texts, s camapp.Status) string {
	switch {
	case s.Running:
		return t.DetectionRunning(s.Cameras)
	case errors.Is(s.Err, camapp.ErrNoCalibratedCamera):
		return t.DetectionWaiting()
	case s.Err != nil:
		return t.DetectionStopped(s.Err.Error())
	}
	return t.DetectionOff()
}

func Overview(model OverviewModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var toggle m.Component
		if model.Status.Running || model.Status.Err != nil {
			toggle = m.Fragment(
				h.Input{Type: h.InputHidden, Name: "on", Value: new("false")},
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.TurnDetectionOff()},
			)
		} else {
			toggle = m.Fragment(
				h.Input{Type: h.InputHidden, Name: "on", Value: new("true")},
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnPrimary, btnSmall), Text: t.TurnDetectionOn()},
			)
		}
		var reporting m.Component
		if model.Status.Reporting {
			reporting = h.Span{Class: "text-white/70"}.With(
				h.Text(t.ThrowsGoTo()),
				h.Text(" "),
				h.Strong{Class: "text-white", Text: model.Board().Server},
				h.Text("."),
			)
		} else {
			reporting = h.Span{Class: "text-white/70"}.With(
				h.Text(t.NotConnectedBefore()),
				h.A{Href: boardActionURL(model.Current, "settings"), Class: linkClass, Text: t.NavSettings()},
				h.Text(t.NotConnectedAfter()),
			)
		}
		var cameraList m.Component
		if len(model.Cameras) == 0 {
			cameraList = notice(t.NoCameras(), "border-amber-400/50 bg-amber-400/10 text-amber-200")
		} else {
			cameraList = m.Fragment(
				h.P{Class: "mb-4 max-w-3xl text-white/60"}.With(
					h.Text(t.CalibrateHintBefore()),
					h.Text(" "),
					h.Strong{Class: "text-white", Text: t.EmptyBoard()},
					h.Text(t.CalibrateHintAfter()+" "),
					h.A{Href: boardURL(model.Current), Class: linkClass, Text: t.RefreshImages()},
				),
				h.Form{
					Method: h.MethodPost,
					Action: boardActionURL(model.Current, "reconnect"),
					Class:  "mb-4 flex flex-wrap items-center gap-3",
				}.With(
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.Reconnect()},
					h.Span{Class: "text-sm text-white/50", Text: t.ReconnectHint()},
				),
			)
		}
		// The list swaps itself whenever darts-o-cam detects something (Server-Sent Events).
		return layout(ctx, t.NavCameras(), model.Current,
			boardTabs(model.Boards, model.Current, ""),
			title(t.NavCameras()),
			errorAlert(model.Error),
			h.Div{Class: "mb-6 flex max-w-3xl flex-col gap-3 rounded-3xl border border-white/10 bg-pub-900/80 p-4"}.With(
				h.Div{Class: "flex flex-wrap items-center justify-between gap-3"}.With(
					h.Span{
						Class: h.Classes(
							h.ClassIf(model.Status.Running, "text-emerald-300"),
							h.ClassIf(!model.Status.Running, "text-amber-300"),
						),
						Text: statusText(t, model.Status),
					},
					h.Form{Method: h.MethodPost, Action: boardActionURL(model.Current, "detect")}.With(toggle),
				),
				reporting,
			),
			m.If(model.SlowJPEG, notice(t.SlowJPEG(), "border-amber-400/50 bg-amber-400/10 text-amber-200")),
			cameraList,
			h.Div{Class: "grid gap-6 md:grid-cols-2"}.With(m.For(model.Cameras, func(c CameraModel) m.Component { return cameraCard(t, c) })),
			sectionTitle(t.LatestDetections()),
			h.Div{
				Ext: m.Attrs(
					htmx.Attrs{Ext: "sse"},
					htmx.SSE{Connect: boardActionURL(model.Current, "events/stream"), Swap: "events"},
				),
			}.With(
				eventList(t, model.Events),
			),
			h.P{Class: "mt-8 text-sm text-white/40", Text: t.ConfigHint(model.Dir)},
		)
	})
}

func cameraCard(t Texts, c CameraModel) m.Component {
	var preview m.Component = m.Fragment()
	if c.Open {
		preview = h.Img{Src: camURL(c.Name, "/frame.jpg"), Class: "w-full", Alt: t.ImageOf(c.Name)}
	}
	device := c.DeviceName
	if c.DeviceModel != "" {
		device += " (" + c.DeviceModel + ")"
	}
	if c.Size != "" {
		device += " · " + c.Size
	}
	var calibration m.Component
	if c.Calibrated {
		calibration = h.Span{Class: "flex items-center gap-2"}.With(
			h.Span{Class: "text-sm text-white/40", Title: t.PixelsPerMM(), Text: c.Scale + " px/mm"},
			badge(t.Calibrated(), "bg-board-green/25 text-emerald-300"),
		)
	} else {
		calibration = badge(t.NotCalibrated(), "bg-amber-400/20 text-amber-300")
	}
	var actions m.Component = m.Fragment()
	if c.Open {
		startLabel := t.Calibrate()
		if c.Calibrated {
			startLabel = t.Recalibrate()
		}
		var checks m.Component = m.Fragment()
		if c.Calibrated {
			checks = m.Fragment(
				h.A{Href: camURL(c.Name, "/check"), Class: btnSecondary, Text: t.CheckGrid()},
				h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/refine")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnSecondary, Text: t.RefineOnly()},
				),
			)
		}
		actions = m.Fragment(
			h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/start")}.With(
				h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: startLabel},
			),
			checks,
		)
	}
	return h.Div{Class: "overflow-hidden rounded-3xl border border-white/10 bg-pub-900/80 shadow-xl shadow-black/30"}.With(
		preview,
		h.Div{Class: "flex flex-col gap-3 p-4"}.With(
			h.Div{Class: "flex items-center justify-between gap-2"}.With(
				h.Span{}.With(
					h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: c.Name},
					h.Text(" "), h.Span{Class: "text-sm text-white/40", Text: device},
				),
				calibration,
			),
			m.If(c.Problem != "", h.P{Class: "text-sm text-red-300", Text: c.Problem}),
			m.If(c.Small, h.P{Class: "text-sm text-amber-300", Text: t.SmallFrames(c.Size)}),
			m.If(c.OtherSize != "", h.P{Class: "text-sm text-amber-300", Text: t.CalibratedForOtherSize(c.OtherSize)}),
			h.Div{Class: "flex flex-wrap gap-2"}.With(
				actions,
				h.A{Href: camURL(c.Name, "/remove"), Class: btnDanger, Text: t.Remove()},
			),
		),
	)
}

func RemovePage(c CameraModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		return layout(ctx, t.RemoveTitle(c.Name), c.BoardID,
			title(t.RemoveQuestion(c.Name)),
			h.P{Class: "mb-4 max-w-3xl text-white/70", Text: t.RemoveHint()},
			h.Div{Class: "flex items-center gap-3"}.With(
				h.Form{Method: h.MethodPost, Action: camURL(c.Name, "/remove")}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnDanger, Text: t.Remove()},
				),
				h.A{Href: boardURL(c.BoardID), Class: linkClass, Text: t.Cancel()},
			),
		)
	})
}

type DevicesModel struct {
	// boardNav's current board is the one preselected for new cameras.
	boardNav
	Devices []camapp.Device
	Error   string
}

func Devices(model DevicesModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var devices []m.Component
		for _, d := range model.Devices {
			var deviceModel m.Component = m.Fragment()
			if d.Model != "" {
				deviceModel = h.Span{Class: "text-sm text-white/40", Text: " (" + d.Model + ")"}
			}
			var action m.Component
			if d.Camera != "" {
				action = badge(t.OnBoardAs(d.Camera), "bg-board-green/25 text-emerald-300")
			} else {
				var boardChoice m.Component = m.Fragment()
				if len(model.Boards) > 1 {
					var options []m.Component
					for _, b := range model.Boards {
						options = append(options, h.Option{Value: new(strconv.Itoa(b.ID)), Selected: b.ID == model.Current, Text: b.Name})
					}
					boardChoice = h.Select{Name: "board", Class: inputClass, Aria: &h.Aria{Label: t.Board()}}.With(options...)
				} else if len(model.Boards) == 1 {
					boardChoice = h.Input{Type: h.InputHidden, Name: "board", Value: new(strconv.Itoa(model.Boards[0].ID))}
				}
				action = h.Form{Method: h.MethodPost, Action: "/devices/add", Class: "flex items-center gap-2"}.With(
					h.Input{Type: h.InputHidden, Name: "id", Value: new(d.ID)},
					boardChoice,
					h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.AddDevice()},
				)
			}
			devices = append(devices, h.Div{Class: "overflow-hidden rounded-3xl border border-white/10 bg-pub-900/80 shadow-xl shadow-black/30"}.With(
				h.Img{
					Src:   snapshotURL(d.ID),
					Class: "aspect-video w-full bg-pub-800 object-cover",
					Alt:   t.ImageUnavailable(d.Name),
				},
				h.Div{Class: "flex flex-wrap items-center justify-between gap-3 p-4"}.With(
					h.Span{}.With(
						h.Span{Class: "font-display text-2xl font-semibold uppercase", Text: d.Name},
						deviceModel,
					),
					action,
				),
			))
		}
		return layout(ctx, t.NavAddCamera(), model.Current,
			title(t.NavAddCamera()),
			h.P{Class: "mb-4 max-w-3xl text-white/60", Text: t.DevicesHint()},
			errorAlert(model.Error),
			h.Form{Method: h.MethodPost, Action: "/devices/refresh", Class: "mb-4 flex flex-wrap items-center gap-3"}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.TakeNewImages()},
				h.Span{Class: "text-sm text-white/50", Text: t.WhichIsWhich()},
			),
			m.If(len(model.Devices) == 0 && model.Error == "", notice(t.NoDevices(), "border-amber-400/50 bg-amber-400/10 text-amber-200")),
			h.Div{Class: "grid gap-6 md:grid-cols-2"}.With(devices...),
			backLink(t, "/"),
		)
	})
}

func snapshotURL(id string) string {
	return "/devices/snapshot.jpg?id=" + url.QueryEscape(id)
}
