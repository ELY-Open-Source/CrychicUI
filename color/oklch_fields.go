package color

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OklchFieldsOptions tune OklchFields.
type OklchFieldsOptions struct {
	// Names label the lightness, chroma and hue inputs.
	Names [3]string
	// Gamut notes a color sRGB screens cannot show.
	Gamut string
}

// OklchFields edits lightness, chroma and hue, noting sRGB's edge.
func OklchFields(label string, value *ui.Signal[s.Color], o OklchFieldsOptions) ui.Element {
	if label == "" || value == nil {
		panic("color: OklchFields needs a label and a color")
	}
	if o.Names == ([3]string{}) {
		o.Names = [3]string{"L", "C", "H"}
	}
	def(&o.Gamut, "Outside sRGB; most screens show the nearest color")
	root := ui.Column().BaseStyle(s.Gap(6)).Style(start).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		var numbers func() [3]float64
		ui.Row().BaseStyle(fieldsBase).Children(func() {
			numbers = channels{
				names: o.Names,
				his:   [3]float64{100, 0.4, 360},
				steps: [3]float64{1, 0.001, 1},
				split: func(v s.Color) [3]float64 {
					l, ch, h := oklch(v)
					return [3]float64{l * 100, ch, h}
				},
				join: func(v [3]float64, alpha uint8) s.Color {
					return s.Oklch(float32(v[0]/100), float32(v[1]), float32(v[2])).Alpha(float32(alpha) / 255)
				},
			}.edit("OklchFields", root, value)
		})
		outside := func() bool {
			v := numbers()
			return !inSRGB(v[0]/100, v[1], v[2])
		}
		ui.Show(outside, func() {
			ui.Row().BaseStyle(row, s.Gap(6)).Style(s.TextColor(s.Palette.Warning), kit.Enter).Children(func() {
				ui.Icon(icon.Must("triangle-alert")).Style(s.Size(16, 16))
				ui.Text(o.Gamut).Style(s.FontSize(kit.Rem(0.85)))
			})
		})
	})
}
