package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilledFieldOptions tune a FilledField.
type FilledFieldOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// FilledField is a filled field whose color animates.
func FilledField(label string, value *ui.Signal[string], o FilledFieldOptions) ui.Element {
	if value == nil {
		panic("input: FilledField needs a value")
	}
	root := stack(4)
	return root.Children(func() {
		name := caption(label)
		in := bare(value, o.Placeholder, fieldPad)
		in.LabelledBy(name).Style(s.Grow(0), filled, s.Radius(kit.Radius(1)), easing,
			s.Background(s.Palette.Surface), s.Focused(s.Background(s.Palette.SurfaceHover)))
		forward(root, in.Element)
	})
}
