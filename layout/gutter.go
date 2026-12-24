package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Gutter reserves n theme units; size changes transition.
func Gutter[V ui.FloatValue](n V) ui.Element {
	need("Gutter", "n", n)
	return ui.Box().Style(sized, s.NoShrink(true), s.Basis(units("Gutter n", n)))
}
