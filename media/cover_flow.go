package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoverFlowOptions tune a CoverFlow.
type CoverFlowOptions struct {
	// Size of a cover; zero gives the default.
	Size float32
	// Item names a cover by number; "Cover %d" by default.
	Item string
}

// CoverFlow turns covers in 3D around the chosen one.
func CoverFlow[V ui.ListValue[Photo]](label string, covers V, at *ui.Signal[string], o CoverFlowOptions) ui.Element {
	all := pictures("CoverFlow", label, covers)
	shown := chosen("CoverFlow", label, all, photoID, at, false)
	def(&o.Item, "Cover %d")
	side, rtl := size("CoverFlow", label, o.Size, 36), mirrored()
	root := group(ui.Box(), label).Focusable().Style(wide, s.Height(times(side, 1.3)), clip)
	pos := ui.AnimateTo(func() float32 { return float32(shown()) }, ui.Snappy)
	now := func() int { return place(all(), photoID, at.Peek()) }
	set := func(to int) {
		list := all()
		to = min(len(list)-1, max(0, to))
		if to < 0 || to == now() {
			return
		}
		at.Set(list[to].ID)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("CoverFlow", "shown", "index", to)
	}
	sideways(root, rtl, func() { set(now() - 1) }, func() { set(now() + 1) })
	root.OnShortcut(0, ui.KeyHome, func() { set(0) }).OnShortcut(0, ui.KeyEnd, func() { set(len(all()) - 1) })
	// Keys never pick under the pointer.
	root.OnShortcut(0, ui.KeyEnter, func() {}).OnShortcut(0, ui.KeySpace, func() {})
	var pressed float32
	byPointer := false
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 {
			pressed, byPointer = ev.X, true
		}
	})
	root.OnClick(func() {
		if !byPointer {
			return
		}
		byPointer = false
		best, mid, sz := -1, root.LayoutBounds().W/2, side()
		dist := func(i int) float32 { return abs(float32(i) - pos.Peek()) }
		for i := range all() {
			x, turn, k := flow(float32(i)-pos.Peek(), sz, rtl())
			half := sz * k * float32(math.Cos(float64(turn)*math.Pi/180)) / 2
			if faded(dist(i)) > 0 && abs(pressed-(mid+x)) <= half && (best < 0 || dist(i) < dist(best)) {
				best = i
			}
		}
		if best >= 0 {
			set(best)
		}
	})
	return root.Children(func() {
		ui.For(all, photoID, func(p Photo) {
			index := func() int { return place(all(), photoID, p.ID) }
			away := func() float32 { return float32(index()) - pos.Get() }
			ui.Box().Style(absolute, s.Left(s.Percent(50)), s.Top(times(side, 0.15)), s.Size(side), s.Radius(kit.Radius(1)), clip, sunk,
				s.ZIndex(func() int { return -int(abs(away()) * 1000) }),
				ui.LivePose(func() s.Transform {
					sz := side()
					x, turn, k := flow(away(), sz, rtl())
					return s.Transform{X: x - sz/2, RotateY: turn, Scale: k, Perspective: sz * 3}
				}), ui.LiveOpacity(func() float32 { return faded(away()) })).
				Role(ui.RoleImage).Label(func() string { return fmt.Sprintf(o.Item, index()+1) }).
				Children(func() { shot(p.Image) })
		})
	})
}

// flow places a cover d away from the front.
func flow(d, sz float32, rtl bool) (x, turn, scale float32) {
	a, sign := min(abs(d), 1), float32(1)
	if d < 0 {
		sign = -1
	}
	x = sign * (a*sz*0.62 + max(abs(d)-1, 0)*sz*0.3)
	turn, scale = -sign*a*55, 1-0.18*a
	if rtl {
		x, turn = -x, -turn
	}
	return x, turn, scale
}

func faded(d float32) float32 { return max(0, min(1, 3-abs(d))) }
