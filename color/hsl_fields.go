package color

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HSLFieldsOptions tune HSLFields.
type HSLFieldsOptions struct {
	// Names label the hue, saturation and lightness inputs.
	Names [3]string
}

// HSLFields edits hue, saturation and lightness; the swatch follows.
func HSLFields(label string, value *ui.Signal[s.Color], o HSLFieldsOptions) ui.Element {
	if label == "" || value == nil {
		panic("color: HSLFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"H", "S", "L"}
	}
	root := ui.Row().BaseStyle(fieldsBase).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		channels{
			names: o.Names,
			his:   [3]float64{360, 100, 100},
			steps: [3]float64{1, 1, 1},
			split: func(v s.Color) [3]float64 {
				h, sat, l := hsl(v)
				return [3]float64{h, sat * 100, l * 100}
			},
			join: func(v [3]float64, alpha uint8) s.Color { return fromHSL(v[0], v[1]/100, v[2]/100, alpha) },
		}.edit("HSLFields", root, value)
	})
}
