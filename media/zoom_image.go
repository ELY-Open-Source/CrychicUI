package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomImageOptions tune a ZoomImage.
type ZoomImageOptions struct {
	// Max zoom; zero gives 4.
	Max float64
	// Height of the view; zero gives the default.
	Height  float32
	In, Out string
}

// ZoomImage zooms in quarter steps; drags pan.
func ZoomImage(label string, image *ui.Bitmap, zoom *ui.Signal[float64], o ZoomImageOptions) ui.Element {
	picture("ZoomImage", label, image)
	if o.Max == 0 {
		o.Max = 4
	}
	bad := fmt.Sprintf("media: ZoomImage %q needs a finite max above 1 and a zoom from 1 to max", label)
	if !(o.Max > 1) || math.IsInf(o.Max, 0) || zoom == nil {
		panic(bad)
	}
	needs(func() bool { return zoom.Get() >= 1 && zoom.Get() <= o.Max }, bad)
	height := size("ZoomImage", label, o.Height, 64)
	def(&o.In, "Zoom in")
	def(&o.Out, "Zoom out")
	const step = 0.25
	view := group(ui.Box(), label).Focusable().Style(wide, s.Height(height), s.Radius(kit.Radius(1)), clip, sunk)
	pan := ui.NewSignal(ui.Point{})
	move := func(dx, dy float32) {
		b, z := view.LayoutBounds(), float32(zoom.Peek()-1)
		lx, ly := z*b.W/2, z*b.H/2
		pan.Set(ui.Point{X: max(-lx, min(lx, pan.Peek().X+dx)), Y: max(-ly, min(ly, pan.Peek().Y+dy))})
	}
	set := func(z float64) {
		z = max(1, min(o.Max, z))
		if z == zoom.Peek() {
			return
		}
		zoom.Set(z)
		move(0, 0)
		view.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("ZoomImage", "zoomed", "zoom", z)
	}
	wheel(view, zoom, o.Max, func(by float64) { set(zoom.Peek() + by*step) })
	closer, wider := func() { set(zoom.Peek() + step) }, func() { set(zoom.Peek() - step) }
	view.OnShortcut(0, ui.KeyEqual, closer).OnShortcut(ui.Shift, ui.KeyEqual, closer).OnShortcut(0, ui.KeyMinus, wider).
		OnShortcut(0, ui.Key0, func() { set(1) })
	reach := kit.Space(6)
	for _, k := range []struct {
		key    ui.Key
		dx, dy float32
	}{{ui.KeyLeft, 1, 0}, {ui.KeyRight, -1, 0}, {ui.KeyUp, 0, 1}, {ui.KeyDown, 0, -1}} {
		view.OnShortcut(0, k.key, func() {
			if zoom.Peek() > 1 {
				move(k.dx*reach(), k.dy*reach())
				sound.Play(sound.Tick)
			}
		})
	}
	moved := false
	dragged(view, func(dx, dy float32) {
		if zoom.Peek() > 1 {
			moved = true
			move(dx, dy)
		}
	}, func() {
		if moved {
			moved = false
			sound.Play(sound.Tick)
			kit.Log("ZoomImage", "panned")
		}
	})
	return view.Children(func() {
		ui.Image(image).Style(fill, ui.LivePose(ui.AnimatedPose{
			Scale: ui.AnimateTo(func() float32 { return float32(zoom.Get()) }, ui.Snappy),
			X:     ui.AnimateTo(func() float32 { return pan.Get().X }, ui.Snappy),
			Y:     ui.AnimateTo(func() float32 { return pan.Get().Y }, ui.Snappy),
		}))
		ui.Row().Style(absolute, s.InsetEnd(kit.Space(2)), s.Bottom(kit.Space(2)), s.Gap(kit.Space(1))).Children(func() {
			round(o.Out, kit.Space(8), fixed("zoom-out")).Style(plate).OnClick(wider)
			round(o.In, kit.Space(8), fixed("zoom-in")).Style(plate).OnClick(closer)
		})
	})
}

// wheel runs by for each notch of 10 spacing units.
func wheel(view ui.Element, zoom *ui.Signal[float64], most float64, by func(steps float64)) {
	notch, spun := kit.Space(10), float32(0)
	view.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY < 0 && zoom.Peek() >= most || ev.DY > 0 && zoom.Peek() <= 1 || ev.DY == 0 {
			return false
		}
		n := notch()
		for spun += ev.DY; spun <= -n; spun += n {
			by(1)
		}
		for ; spun >= n; spun -= n {
			by(-1)
		}
		return true
	})
}
