package layout

import (
	"github.com/egoist/mygo/ui"
)

// Reveal rises and fades content in once it shows.
func Reveal(content func()) ui.Element {
	need("Reveal", "content", content)
	root, hidden := ui.Box(), ui.NewSignal(true)
	ui.Watch(root.InView(ui.InViewOptions{}).Get, func(in, _ bool) {
		if in {
			hidden.Set(false)
		}
	})
	toward := func(away, rest float32) func() float32 {
		return func() float32 {
			if hidden.Get() {
				return away
			}
			return rest
		}
	}
	clear := ui.Smooth
	clear.NonMotion = true
	return root.Children(func() {
		ui.Box().Style(ui.LivePose(ui.AnimatedPose{Y: ui.AnimateTo(toward(12, 0), ui.Smooth)}),
			ui.LiveOpacity(ui.AnimateTo(toward(0, 1), clear))).Children(content)
	})
}
