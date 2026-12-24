package motion

import (
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// along is a size's extent on the marquee's axis.
func along(z ui.Size, vertical bool) float32 {
	if vertical {
		return z.Height
	}
	return z.Width
}

// belt loops copies of content enough to fill the view.
func belt(vertical bool, speed func() float32, content func()) ui.Element {
	c, gap := ui.Current(), kit.Space(8)
	clip, base := s.ClipX, s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(32))
	if vertical {
		clip, base = s.ClipY, s.Gap(32)
	}
	root := ui.Box().Style(s.Overflow(clip))
	view, offset, hovered := root.Size(), ui.NewSignal[float32](0), ui.NewSignal(false)
	var one ui.Element
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if size := along(one.Size().Peek(), vertical); size > 0 {
			next := offset.Peek() + speed()*float32(f.Delta.Seconds())
			offset.Set(float32(math.Mod(float64(next), float64(size+gap()))))
		}
		return true
	})
	ui.Watch(func() bool { return hovered.Get() || c.Preferences().ReduceMotion }, func(paused, _ bool) {
		if paused {
			loop.Stop()
		} else {
			loop.Start()
		}
	})
	shift := ui.LivePose(func() s.Transform {
		switch at := offset.Get(); {
		case vertical:
			return s.Transform{Y: -at}
		case c.Direction() == ui.RightToLeft:
			return s.Transform{X: at}
		default:
			return s.Transform{X: -at}
		}
	})
	return root.OnHover(hovered.Set).Children(func() {
		ui.Box().BaseStyle(base).Style(s.AlignSelf(s.Start), s.NoShrink(true), shift).Children(func() {
			one = ui.Box().Children(content)
			ui.For(func() []int {
				more := 1
				if size, room := along(one.Size().Get(), vertical), along(view.Get(), vertical); size > 0 && room > 0 {
					more = max(more, int(math.Ceil(float64(room/(size+gap())))))
				}
				return identity(more)
			}, same[int], func(int) { ui.Box().Children(content) })
		})
	})
}
