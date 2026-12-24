package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapse shows content while open; its height springs.
func Collapse[V ui.BoolValue](open V, content func()) ui.Element {
	need("Collapse", "open", open)
	need("Collapse", "content", content)
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Show(open, func() { ui.Column().Style(springy, folds, s.Width(s.Fill)).Children(content) })
	})
}
