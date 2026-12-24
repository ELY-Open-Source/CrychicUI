package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var popping = s.Of(moving(ui.Snappy, nil), s.Enter(s.Scale(0.95), s.Y(8), s.Opacity(0)), s.Exit(s.Scale(0.95), s.Y(8), s.Opacity(0)))

// Presence scales and fades content in and out.
func Presence[V ui.BoolValue](shown V, content func()) ui.Element {
	if content == nil {
		panic("motion: Presence needs content")
	}
	need(shown, "Presence", "shown")
	return ui.Box().Children(func() {
		ui.Show(shown, func() { ui.Box().Style(popping).Children(content) })
	})
}
