package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Inline is a wrapping row in theme gaps; size animates.
func Inline[V ui.FloatValue](gap V, content func()) ui.Element {
	need("Inline", "gap", gap)
	need("Inline", "content", content)
	return ui.Box().BaseStyle(rowed, s.Wrap(true)).Style(sized, s.Gap(units("Inline gap", gap))).Children(content)
}
