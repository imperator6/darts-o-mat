package view

import (
	"context"
	"strconv"

	"github.com/sj14/darts-o-mat/internal/server/domain/game/segmenttraining"
	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func trainingPresetLink(preset, label string) h.A {
	link := modeLink("/?mode=segment_training&preset=" + preset)
	link.Class = h.Classes(btnSecondary, btnSmall)
	link.Text = label
	return link
}

func trainingRules(t Texts, r segmenttraining.Settings, roundLimit int) m.Component {
	if r.Shanghai {
		return m.Fragment(
			h.Input{Type: h.InputHidden, Name: "hits", Value: new("shanghai")},
			fieldset(t.Shanghai(), h.P{Class: hintClass, Text: t.ShanghaiRules()}),
			trainingRange(t, r),
		)
	}
	target := func(name string, checked bool, label string) h.Label {
		return checkboxLabel("training-"+name, name, "on", checked, h.Text(label))
	}
	return m.Fragment(
		fieldset(t.TargetFields(), h.Div{Class: "flex flex-wrap gap-4"}.With(
			target("inner", r.Inner, t.Inner()),
			target("outer", r.Outer, t.Outer()),
			target("single", r.Single, t.Single()),
			target("double", r.Double, t.Double()),
			target("triple", r.Triple, t.Triple()),
			target("any", r.Any, t.AnyField()),
			target("bull", r.Bull, t.Bull()),
		)),
		fieldset(t.TrainingWinCondition(),
			chips(
				m.For(hitOptions, func(option filterOption) h.Label {
					return choice("hits", option.Value, option.Label, r.HasHitGoal() && option.Value == strconv.Itoa(r.Hits))
				}),
				choice("hits", "all", t.TrainingAll(), r.AllTargets),
				choice("hits", "sequence", t.TrainingFinishSequence(), r.FinishSequence),
			),
			h.P{Class: hintClass, Text: t.TrainingSequenceRequirements()},
		),
		trainingOptions(t, r),
		h.Div{
			Ext:  htmx.Attrs{Get: "/training/goal", Trigger: "change from:closest form", Include: "closest form", Sync: "this:replace"},
			Aria: &h.Aria{Live: "polite"},
		}.With(TrainingGoal(r, roundLimit)),
	)
}

func trainingRange(t Texts, r segmenttraining.Settings) h.Fieldset {
	number := func(name string, value int, label string) h.Input {
		return h.Input{
			Type: h.InputNumber, Name: name, Min: "1", Max: "20", Required: true,
			Value: new(strconv.Itoa(value)), Aria: &h.Aria{Label: label}, Class: inputClass,
		}
	}
	return fieldset(t.TrainingRange(), h.Div{Class: "grid grid-cols-2 gap-3"}.With(
		number("first", r.Start(), t.TrainingStart()),
		number("last", r.End(), t.TrainingEnd()),
	))
}

func trainingOptions(t Texts, r segmenttraining.Settings) h.Details {
	return h.Details{Open: r.Custom(), Class: "rounded-xl bg-white/5 p-4"}.With(
		h.Summary{Class: "cursor-pointer font-semibold", Text: t.CustomTraining()},
		h.Div{Class: "mt-4 flex flex-col gap-4"}.With(
			h.P{Class: "text-sm text-white/70", Text: t.TrainingHint()},
			trainingRange(t, r),
			fieldset(t.TrainingOrder(), chips(m.For(trainingOrders(t, ""), func(o filterOption) h.Label {
				return choice("order", o.Value, o.Label, r.Order == o.Value)
			}))),
			checkboxLabel("training-personal", "personal", "on", r.Personal, h.Text(t.TrainingPersonal())),
			h.Label{Class: "flex flex-wrap items-center justify-between gap-2", Text: t.TrainingChange()}.With(
				h.Input{
					Type: h.InputNumber, Name: "after_hits", Min: "0", Max: strconv.Itoa(segmenttraining.MaxHits),
					Required: true, Value: new(strconv.Itoa(r.AfterHits)), Class: h.Classes(inputClass, "w-24!"),
				},
			),
			h.Div{}.With(
				checkboxLabel("training-skips", "multiplier_skips", "on", r.MultiplierSkips, h.Text(t.FilterSkips())),
				h.Div{ID: "training-skips-hint", Aria: &h.Aria{Live: "polite"}}.With(trainingSkipsHint(t, r)),
				m.If(r.CanSkip(), h.Noscript{}.With(h.P{Class: hintClass, Text: t.TrainingSkipsUnavailable()})),
			),
		),
	)
}

// TrainingPreview updates the goal and the skip hint without resetting the form controls.
func TrainingPreview(r segmenttraining.Settings, roundLimit int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		return m.Fragment(
			TrainingGoal(r, roundLimit),
			h.Div{ID: "training-skips-hint", Ext: htmx.Attrs{SwapOOB: "innerHTML"}}.With(trainingSkipsHint(T(ctx), r)),
		)
	})
}

func trainingSkipsHint(t Texts, r segmenttraining.Settings) h.P {
	text := t.TrainingSkipsUnavailable()
	if r.CanSkip() {
		text = t.TrainingSkips()
	}
	return h.P{Class: hintClass, Text: text}
}

// TrainingGoal previews the goal using the same rules as the replay.
func TrainingGoal(r segmenttraining.Settings, roundLimit int) m.Component {
	return m.WithContext(func(ctx context.Context) m.Component {
		t := T(ctx)
		if r.FinishSequence && r.Bull && r.Validate() == nil {
			return h.P{Class: hintClass, Text: t.TrainingBullFinish()}
		}
		if !r.AllTargets || r.Validate() != nil {
			return m.Fragment()
		}
		count := r.Goal()
		return m.Fragment(
			h.P{Class: "font-semibold", Text: t.TrainingGoalCount(count)},
			h.P{Class: "text-sm text-white/70", Text: t.TrainingGoalScoring()},
			m.If(r.AfterHits == 0 && count > roundLimit, h.P{Class: "mt-2 text-sm text-amber-300", Text: t.TrainingGoalLimit(roundLimit)}),
		)
	})
}
