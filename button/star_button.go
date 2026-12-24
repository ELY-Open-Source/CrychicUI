package button

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarButtonOptions tune a StarButton.
type StarButtonOptions struct {
	// Label names the action.
	Label string
}

var starred = s.Of(s.TextColor(s.Palette.Warning), s.Rotate(180))

// StarButton fills and spins a star when toggled.
func StarButton(on *ui.Signal[bool], o StarButtonOptions) ui.Element {
	if on == nil {
		panic("button: StarButton needs state")
	}
	if o.Label == "" {
		o.Label = "Star"
	}
	b := square(o.Label).Checked(on).Style(surface, s.Radius(kit.Radius(1)))
	return toggles(b, on, "StarButton", "on").Children(func() {
		fillable("star", on).Style(snappy, s.When(on, starred))
	})
}

// fillable is a glyph that fills while on.
func fillable(name string, on *ui.Signal[bool]) ui.Element {
	return ui.Icon(func() *ui.SVG {
		if on.Get() {
			return icon.Filled(name)
		}
		return icon.Must(name)
	}).ContentTransition(ui.ContentTransition{}).Style(small)
}
