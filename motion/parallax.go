package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ParallaxOptions tune a Parallax.
type ParallaxOptions struct {
	// Height is the scene's height; 40 spaces when zero.
	Height float32
}

// ParallaxLayer is one layer of a Parallax, back to front.
type ParallaxLayer struct {
	// ID stays the same for the life of a layer.
	ID string
	// Depth is how far the layer moves; 0 stays.
	Depth float32
}

// Parallax moves each layer against the pointer by its depth.
func Parallax[V ui.ListValue[ParallaxLayer]](layers V, layer func(id string), o ParallaxOptions) ui.Element {
	if empty[ParallaxLayer](layers) || layer == nil {
		panic("motion: Parallax needs depths and a layer")
	}
	read, shift := list[ParallaxLayer]("Parallax", layers), kit.Space(4)
	all := follow("Parallax", func() []ParallaxLayer {
		scene := read()
		for _, l := range scene {
			finite("Parallax", float64(l.Depth))
		}
		return scene
	}, func(l ParallaxLayer) string { return l.ID })
	root := ui.Box().Style(s.Width(s.Fill), s.Height(positive("Parallax", "Height", o.Height, kit.Space(40))),
		s.Overflow(s.Clip), s.Radius(kit.Radius(1)))
	dx, dy := ui.NewAnimated(0, ui.Smooth), ui.NewAnimated(0, ui.Smooth)
	pointing(root, func(x, y float32, over bool) {
		b := root.LayoutBounds()
		if !over || b.W <= 0 || b.H <= 0 {
			dx.Set(0)
			dy.Set(0)
			return
		}
		dx.Set(x/b.W*2 - 1)
		dy.Set(y/b.H*2 - 1)
	})
	return root.Children(func() {
		each(all, func(id string, at func() spot[ParallaxLayer]) {
			ui.Box().Style(over, s.Top(0), s.Bottom(0), s.Left(0), s.Right(0), ui.LivePose(func() s.Transform {
				d := -at().item.Depth * shift()
				return s.Transform{X: d * dx.Get(), Y: d * dy.Get()}
			})).Children(func() { layer(id) })
		})
	})
}
