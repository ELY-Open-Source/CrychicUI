package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AdornedFieldOptions tune an AdornedField.
type AdornedFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// AdornedField has prefix and suffix slots with focus tint.
func AdornedField(label string, value *ui.Signal[string], prefix, suffix func(), o AdornedFieldOptions) ui.Element {
	if value == nil {
		panic("input: AdornedField needs a value")
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		row := frame().BaseStyle(across, s.Gap(8), s.Padding(0, 8))
		row.Style(easing, s.FocusWithin(s.Background(s.Palette.Accent.Alpha(0.08)))).Children(func() {
			if prefix != nil {
				ui.Row().Children(prefix)
			}
			in := bare(value, o.Placeholder, s.Padding(8, 0))
			in.LabelledBy(name)
			forward(root, in.Element)
			if suffix != nil {
				ui.Row().Children(suffix)
			}
		})
	})
}
