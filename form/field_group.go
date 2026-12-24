package form

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shake goes a unit of spacing to each side.
var shake = []ui.Keyframe{{Value: 0}, {At: 50 * time.Millisecond, Value: -1}, {At: 100 * time.Millisecond, Value: 1},
	{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}

// FieldGroupOptions tune a FieldGroup.
type FieldGroupOptions struct {
	// Help is caller copy, read once.
	Help string
	// Error follows; its text marks controls invalid.
	Error func() string
}

// FieldGroup labels a control; its error shakes in.
func FieldGroup(label string, o FieldGroupOptions, control func()) ui.Element {
	if label == "" || control == nil {
		panic("form: FieldGroup needs a label and a control")
	}
	f := ui.Field(label, control).Style(filled).Description(o.Help)
	if o.Error == nil {
		return f.Element
	}
	problem := ui.NewMemo(func() string { return o.Error() })
	x, reach := ui.NewAnimated(0, ui.Animation{}), kit.Space(1)
	ui.Watch(problem.Get, func(now, _ string) {
		if now != "" {
			x.Play(shake)
		}
	})
	return f.Error(problem).Style(ui.LivePose(func() s.Transform { return s.Transform{X: x.Get() * reach()} })).Element
}
