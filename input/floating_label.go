package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FloatingLabelOptions tune a FloatingLabel.
type FloatingLabelOptions struct {
	// Placeholder is used while the value is empty.
	Placeholder string
}

// FloatingLabel floats its label on focus or value.
func FloatingLabel(label string, value *ui.Signal[string], o FloatingLabelOptions) ui.Element {
	if value == nil {
		panic("input: FloatingLabel needs a value")
	}
	root := frame().BaseStyle(s.Height(56)).Style(s.FocusWithin(s.BorderColor(s.Palette.Accent)))
	// MyGo merges Hover over FocusWithin, so it goes while focused.
	root.Style(s.When(func() bool { return !root.FocusWithin() }, s.Hover(s.BorderColor(s.Palette.BorderStrong))))
	return root.Children(func() {
		in := ui.TextInputBase(value).Placeholder(o.Placeholder)
		in.Label(label).BaseStyle(s.Cursor(s.CursorText), s.Padding(20, 12, 8, 12)).
			Style(filled, s.Height(s.Fill))
		forward(root, in.Element)
		ease := func(rest, up func() float32) *ui.Animated {
			return ui.AnimateTo(func() float32 {
				if root.FocusWithin() || value.Get() != "" {
					return up()
				}
				return rest()
			}, ui.Snappy)
		}
		size := ease(kit.Rem(1), kit.Rem(0.85))
		kit.Muted(label).PassThrough(true).Style(s.Position(s.Absolute), s.Left(kit.Space(3)), s.Top(0), s.FontSize(size.Get),
			ui.LivePose(ui.AnimatedPose{Y: ease(kit.Space(4), kit.Space(2))}))
	})
}
