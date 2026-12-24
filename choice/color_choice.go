package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	swatchBase = s.Of(line, s.Size(32, 32), s.Padding(3))
	swatchLook = s.Of(round, s.BorderWidth(2), s.BorderColor(s.Transparent), s.Hover(s.BorderColor(s.Palette.Border)),
		s.Checked(s.BorderColor(s.Palette.Accent)))
	swatchFace = s.Of(round, s.Width(s.Fill), s.Height(s.Fill), s.BorderWidth(1), s.BorderColor(kit.Shade(0.1)))
)

// Swatch is a named color.
type Swatch struct {
	ID, Name string
	Color    s.Color
}

func swatchID(it Swatch) string { return it.ID }

// ColorChoice is swatch radios; the chosen one rings.
func ColorChoice[V ui.ListValue[Swatch]](label string, swatches V, selected *ui.Signal[string]) ui.Element {
	items := entries("ColorChoice", kit.List[Swatch](swatches), swatchID, func(it Swatch) string { return it.Name }, nil)
	oneOf("ColorChoice needs a label and a valid selection", label, items, swatchID, selected)
	return picker(func() {
		kit.Log("ColorChoice", "selected", "index", place(items(), swatchID, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, swatchID, func(it Swatch) {
			b := heard(ui.RadioBase(selected, it.ID)).Label(it.Name).Tooltip(it.Name).BaseStyle(swatchBase).Style(swatchLook)
			kit.Press(b).Children(func() { ui.Box().Style(swatchFace, s.Background(it.Color)) })
		})
	}).Label(label).BaseStyle(wrapped)
}
