package motion

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var resizing = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Size: true})

// CrossFade shows a or b, fading one into the other.
func CrossFade[V ui.BoolValue](showB V, a, b func()) ui.Element {
	if a == nil || b == nil {
		panic("motion: CrossFade needs two contents")
	}
	need(showB, "CrossFade", "showB")
	return ui.Box().Style(resizing).Children(func() {
		ui.Show(showB, func() { ui.Box().Style(fade).Children(b) }, func() { ui.Box().Style(fade).Children(a) })
	})
}
