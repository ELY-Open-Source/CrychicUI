package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stack is a column gapped in theme units; size animates.
func Stack[V ui.FloatValue](gap V, content func()) ui.Element {
	need("Stack", "gap", gap)
	need("Stack", "content", content)
	return ui.Column().Style(sized, s.Gap(units("Stack gap", gap))).Children(content)
}
