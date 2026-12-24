package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FollowerOptions tune a Follower.
type FollowerOptions struct {
	// Height is the area's height; 40 spaces when zero.
	Height float32
}

var lag = ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.3}}

// Follower's dot trails the pointer on a spring.
func Follower(o FollowerOptions) ui.Element {
	root := ui.Box().Style(s.Width(s.Fill), s.Height(positive("Follower", "Height", o.Height, kit.Space(40))),
		s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	x, y, half, held := ui.NewAnimated(0, lag), ui.NewAnimated(0, lag), kit.Space(2), false
	center := func(z ui.Size) {
		x.Set(z.Width / 2)
		y.Set(z.Height / 2)
	}
	size := root.Size()
	ui.Watch(size.Get, func(z, _ ui.Size) {
		if !held {
			center(z)
		}
	})
	pointing(root, func(px, py float32, over bool) {
		held = over
		if !over {
			center(size.Peek())
			return
		}
		x.Set(px)
		y.Set(py)
	})
	return root.Children(func() {
		ui.Box().BaseStyle(s.Size(16)).Style(over, s.Top(0), s.Left(0), s.Radius(999), s.Background(s.Palette.Accent),
			ui.LivePose(func() s.Transform { return s.Transform{X: x.Get() - half(), Y: y.Get() - half()} }))
	})
}
