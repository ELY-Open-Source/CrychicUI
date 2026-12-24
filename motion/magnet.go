package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Magnet pulls content toward the pointer while it is near.
func Magnet(content func()) ui.Element {
	if content == nil {
		panic("motion: Magnet needs content")
	}
	root := ui.Box().BaseStyle(s.Padding(24))
	dx, dy := ui.NewAnimated(0, ui.Snappy), ui.NewAnimated(0, ui.Snappy)
	pointing(root, func(x, y float32, over bool) {
		if !over {
			dx.Animate(0, ui.Bouncy)
			dy.Animate(0, ui.Bouncy)
			return
		}
		b := root.LayoutBounds()
		dx.Set((x - b.W/2) * 0.25)
		dy.Set((y - b.H/2) * 0.25)
	})
	return root.Children(func() {
		ui.Box().Style(ui.LivePose(ui.AnimatedPose{X: dx, Y: dy})).Children(content)
	})
}
