package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputGroup joins inputs and one action with shared borders.
func InputGroup(labels []string, values []*ui.Signal[string], actionLabel string, onAction func()) ui.Element {
	if len(labels) == 0 || len(labels) != len(values) || actionLabel == "" || onAction == nil {
		panic("input: InputGroup needs one value per label and an action")
	}
	for _, value := range values {
		if value == nil {
			panic("input: InputGroup needs every value")
		}
	}
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal)).Style(filled)
	return root.Children(func() {
		for i, label := range labels {
			in := bare(values[i], label, fieldPad)
			in.Label(label).Style(s.Basis(0), s.Background(s.Palette.Background), s.BorderColor(s.Palette.Border))
			if i == 0 {
				in.Style(s.BorderWidth(1, 0, 1, 1), corners(1, 0))
			} else {
				in.Style(s.BorderWidth(1, 0, 1, 0))
			}
			forward(root, in.Element)
		}
		action := ui.ButtonBase().Label(actionLabel).BaseStyle(buttonBase, fieldPad).
			Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(1, 1, 1, 0),
				s.BorderColor(s.Palette.Accent), corners(0, 1))
		kit.OnClick(action, sound.Tap, onAction).Children(func() { ui.Text(actionLabel).Style(s.SingleLine(true)) })
	})
}

// corners rounds the left and right ends.
func corners(left, right float32) s.Attr {
	l, r := kit.Radius(left), kit.Radius(right)
	return s.Dynamic(func() s.Attr { return s.Radius(l(), r(), r(), l()) })
}
