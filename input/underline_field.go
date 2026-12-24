package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnderlineFieldOptions tune an UnderlineField.
type UnderlineFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

var underline = s.Of(s.Position(s.Absolute), s.Bottom(0), s.Left(0), s.Right(0))

// UnderlineField grows an underline from its center on focus.
func UnderlineField(label string, value *ui.Signal[string], o UnderlineFieldOptions) ui.Element {
	if value == nil {
		panic("input: UnderlineField needs a value")
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		ui.Box().Style(filled).Children(func() {
			in := bare(value, o.Placeholder, s.Padding(8, 0))
			in.LabelledBy(name).Style(s.Grow(0), filled)
			forward(root, in.Element)
			ui.Box().Style(underline, s.Height(1), s.Background(s.Palette.Border))
			ui.Box().BaseStyle(s.Height(2)).Style(underline, s.Background(s.Palette.Accent), easing, s.ScaleX(func() float32 {
				if in.Focused() {
					return 1
				}
				return 0
			}))
		})
	})
}
