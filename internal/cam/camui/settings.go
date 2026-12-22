package camui

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/cam/camapp"
	"github.com/sj14/darts-o-mat/internal/cam/vision"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type SettingsModel struct {
	Boards []camapp.Board // all, as saved, for the tabs
	// Board is what the form shows: its settings as saved, or as entered if they
	// couldn't be saved.
	Board camapp.Board
	Saved bool
	Error string
}

// boardField is the name of a board's field in the settings form.
func boardField(id int, field string) string {
	return "board." + strconv.Itoa(id) + "." + field
}

func sizeValue(w, h int) string {
	return strconv.Itoa(w) + "x" + strconv.Itoa(h)
}

// numberField is an input of the detection's thresholds in the settings.
type numberField struct {
	Name, Label, Unit, Hint, Value, Step string
}

func dec(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

// detectionFields are the detection's thresholds, as fields of the settings form.
func detectionFields(t Texts, o vision.WatchOptions) []numberField {
	d := o.Detect
	return []numberField{
		{"diff_threshold", t.DiffThreshold(), "0–255", t.DiffThresholdHint(), strconv.Itoa(int(d.DiffThreshold)), "1"},
		{"weak_threshold", t.WeakThreshold(), "0–255", t.WeakThresholdHint(), strconv.Itoa(int(d.WeakThreshold)), "1"},
		{"blur", t.Blur(), "mm", t.BlurHint(), dec(d.Blur), "0.01"},
		{"min_area", t.MinArea(), "mm²", t.MinAreaHint(), dec(d.MinArea), "0.01"},
		{"min_speck", t.MinSpeck(), "mm²", t.MinSpeckHint(), dec(d.MinSpeck), "0.01"},
		{"min_elongation", t.MinElongation(), t.LengthToWidth(), t.MinElongationHint(), dec(d.MinElongation), "0.1"},
		{"gap", t.Gap(), "mm", t.GapHint(), dec(d.Gap), "0.01"},
		{"axis_distance", t.AxisDistance(), "mm", t.AxisDistanceHint(), dec(d.AxisDistance), "0.01"},
		{"tip_shift", t.TipShift(), "mm", t.TipShiftHint(), dec(d.TipShift), "0.01"},
		{"sample_step", t.SampleStep(), "mm", t.SampleStepHint(), dec(o.SampleStep), "0.01"},
		{"motion_threshold", t.MotionThreshold(), "0–255", t.MotionThresholdHint(), strconv.Itoa(int(o.MotionThreshold)), "1"},
		{"motion_area", t.MotionArea(), "mm²", t.MotionAreaHint(), dec(o.MotionArea), "0.01"},
		{"stable_frames", t.StableFrames(), t.Frames(), t.StableFramesHint(), strconv.Itoa(o.StableFrames), "1"},
		{"takeout_area", t.TakeoutArea(), "mm²", t.TakeoutAreaHint(), dec(o.TakeoutArea), "0.01"},
	}
}

func SettingsPage(model SettingsModel) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		var sizes []m.Component
		for _, size := range Sizes {
			sizes = append(sizes, h.Option{
				Value:    new(sizeValue(size[0], size[1])),
				Selected: size[0] == model.Board.Width && size[1] == model.Board.Height,
				Text:     strconv.Itoa(size[0]) + " × " + strconv.Itoa(size[1]),
			})
		}
		var detection []m.Component
		for _, f := range detectionFields(t, model.Board.Detection) {
			detection = append(detection, h.Label{Class: "flex flex-col gap-1"}.With(
				h.Span{Class: "font-semibold"}.With(
					h.Text(f.Label),
					h.Text(" "),
					h.Span{Class: "text-sm font-normal text-white/40", Text: "(" + f.Unit + ")"},
				),
				h.Input{Type: h.InputNumber, Name: f.Name, Value: new(f.Value), Step: f.Step, Min: "0", Class: inputClass},
				h.Span{Class: "text-sm text-white/50", Text: f.Hint},
			))
		}
		// Belongs to its own form below: Enter in a field submits with the form's first
		// button, which must be the save button, not this one.
		var removeBoard m.Component = m.Fragment()
		if len(model.Boards) > 1 {
			removeBoard = h.Form{Method: h.MethodPost, Action: "/boards/" + strconv.Itoa(model.Board.ID) + "/remove"}.With(
				h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnDanger, btnSmall), Text: t.RemoveBoard()},
			)
		}
		return layout(ctx, t.NavSettings(), model.Board.ID,
			boardTabs(model.Boards, model.Board.ID, "/settings"),
			title(t.NavSettings()),
			errorAlert(model.Error),
			m.If(model.Saved, notice(t.Saved(), "border-board-green/50 bg-board-green/15 text-emerald-200")),
			h.Form{Method: h.MethodPost, Action: boardActionURL(model.Board.ID, "settings"), Class: "flex max-w-2xl flex-col gap-6"}.With(
				h.Fieldset{Class: "flex flex-col gap-3"}.With(
					h.Legend{
						Class: "mb-2 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  "darts-o-mat",
					},
					h.P{Class: "text-white/60", Text: t.ServerHint()},
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.BoardName()},
						h.Input{Type: h.InputText, Name: "name", Value: new(model.Board.Name), Class: inputClass},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.Server()},
						h.Input{
							Type:        h.InputURL,
							Name:        "server",
							Value:       new(model.Board.Server),
							Placeholder: "http://localhost:3000",
							Class:       inputClass,
						},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.CameraToken()},
						h.Input{
							Type:         h.InputText,
							Name:         "token",
							Value:        new(model.Board.Token),
							Autocomplete: "off",
							Spellcheck:   new(false),
							Class:        inputClass,
						},
					),
				),
				h.Fieldset{Class: "flex flex-col gap-3"}.With(
					h.Legend{
						Class: "mb-2 font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  t.NavCameras(),
					},
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.FrameSize()},
						h.Select{Name: "size", Class: inputClass}.With(sizes...),
						h.Span{Class: "text-sm text-white/50", Text: t.FrameSizeHint()},
					),
					h.Label{Class: "flex flex-col gap-1"}.With(
						h.Span{Class: "font-semibold", Text: t.FPS()},
						h.Input{Type: h.InputNumber, Name: "fps", Min: "1", Max: "30", Value: new(strconv.Itoa(model.Board.FPS)), Class: inputClass},
						h.Span{Class: "text-sm text-white/50", Text: t.FPSHint()},
					),
				),
				h.Details{Class: "rounded-2xl border border-white/10 bg-pub-900/60 p-4"}.With(
					h.Summary{
						Class: "cursor-pointer font-display text-2xl font-extrabold uppercase tracking-wide text-board-cream",
						Text:  t.Advanced(),
					},
					h.P{Class: "mt-3 text-white/60", Text: t.AdvancedHint()},
					h.Div{Class: "mt-4 grid gap-4 sm:grid-cols-2"}.With(detection...),
					h.Button{
						Type:  h.ButtonSubmit,
						Form:  "detection-defaults",
						Class: h.Classes(btnSecondary, btnSmall, "mt-4"),
						Text:  t.Defaults(),
					},
				),
				h.Div{Class: "flex items-center gap-3"}.With(
					h.Button{Type: h.ButtonSubmit, Class: btnPrimary, Text: t.Save()},
					h.A{Href: boardURL(model.Board.ID), Class: linkClass, Text: t.Back()},
				),
			),
			h.Form{ID: "detection-defaults", Method: h.MethodPost, Action: boardActionURL(model.Board.ID, "settings/defaults")},
			sectionTitle(t.Boards()),
			h.Div{Class: "flex flex-wrap gap-3"}.With(
				h.Form{Method: h.MethodPost, Action: "/boards/add"}.With(
					h.Button{Type: h.ButtonSubmit, Class: h.Classes(btnSecondary, btnSmall), Text: t.AddBoard()},
				),
				removeBoard,
			),
		)
	})
}
