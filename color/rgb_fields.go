package color

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RGBFieldsOptions tune RGBFields.
type RGBFieldsOptions struct {
	// Names label the red, green and blue inputs.
	Names [3]string
}

// RGBFields edits red, green and blue; the swatch follows.
func RGBFields(label string, value *ui.Signal[s.Color], o RGBFieldsOptions) ui.Element {
	if label == "" || value == nil {
		panic("color: RGBFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"R", "G", "B"}
	}
	root := ui.Row().BaseStyle(fieldsBase).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		channels{
			names: o.Names,
			his:   [3]float64{255, 255, 255},
			steps: [3]float64{1, 1, 1},
			split: func(v s.Color) [3]float64 { return [3]float64{float64(v.R), float64(v.G), float64(v.B)} },
			join: func(v [3]float64, alpha uint8) s.Color {
				return rgba(uint8(v[0]+0.5), uint8(v[1]+0.5), uint8(v[2]+0.5), alpha)
			},
		}.edit("RGBFields", root, value)
	})
}
