package motion

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbitOptions tune an Orbit.
type OrbitOptions struct {
	// Radius is the path's radius; 12 spaces when zero.
	Radius float32
}

// Orbit circles items around a center.
func Orbit[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, item func(T), o OrbitOptions) ui.Element {
	if empty[T](items) || item == nil {
		panic("motion: Orbit needs n ≥ 1 and an item")
	}
	all := follow("Orbit", list[T]("Orbit", items), key)
	r, slot := positive("Orbit", "Radius", o.Radius, kit.Space(12)), kit.Space(8)
	k := ui.Loop(8*time.Second, ui.Linear)
	root := ui.Box().Style(s.NoShrink(true), s.Size(func() float32 { return 2*r() + slot() }))
	root.Draw(func(p *ui.Painter, b ui.Rect) {
		var ring ui.Path
		p.StrokePath(ring.Circle(b.X+b.W/2, b.Y+b.H/2, (b.W-p.Theme().Space(8))/2), 1, s.Palette.Border)
	})
	return root.Children(func() {
		each(all, func(_ K, at func() spot[T]) {
			ui.Box().BaseStyle(centered, s.Size(32)).Style(over, s.Top(r), s.Left(r), ui.LivePose(func() s.Transform {
				a := 2 * math.Pi * (float64(k.Get()) + float64(at().index)/float64(at().count))
				return s.Transform{X: r() * float32(math.Cos(a)), Y: r() * float32(math.Sin(a))}
			})).Children(inner(at, key, item))
		})
	})
}
