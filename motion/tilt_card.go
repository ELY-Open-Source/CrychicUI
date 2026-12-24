package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TiltCard tilts toward the pointer, then springs flat.
func TiltCard(content func()) ui.Element {
	if content == nil {
		panic("motion: TiltCard needs content")
	}
	rx, ry, depth := ui.NewAnimated(0, ui.Snappy), ui.NewAnimated(0, ui.Snappy), kit.Space(200)
	root := kit.Card().BaseStyle(s.Padding(16)).Style(ui.LivePose(func() s.Transform {
		return s.Transform{RotateX: rx.Get(), RotateY: ry.Get(), Perspective: depth()}
	}))
	pointing(root, func(x, y float32, over bool) {
		b := root.LayoutBounds()
		if !over || b.W <= 0 || b.H <= 0 {
			rx.Animate(0, ui.Bouncy)
			ry.Animate(0, ui.Bouncy)
			return
		}
		ry.Set((x/b.W - 0.5) * 16)
		rx.Set(-(y/b.H - 0.5) * 16)
	})
	return root.Children(content)
}
