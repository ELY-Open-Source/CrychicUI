package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage scales fixed-size content to fit, letterboxed; scale springs.
func Stage[W, H ui.FloatValue](w W, h H, content func()) ui.Element {
	need("Stage", "w", w)
	need("Stage", "h", h)
	need("Stage", "content", content)
	side := func(read func() float32) func() float32 {
		return func() float32 {
			v := read()
			if !finite(v) || v <= 0 {
				panic("layout: Stage size must be finite and positive")
			}
			return v
		}
	}
	wide, high := side(number(w)), side(number(h))
	root := ui.Box()
	size := root.Size()
	fit := ui.AnimateTo(func() float32 {
		room := size.Get()
		if room.Width <= 0 || room.Height <= 0 {
			return 1
		}
		return min(room.Width/wide(), room.Height/high())
	}, ui.Snappy)
	return root.Style(filled, s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface)).
		Children(func() {
			ui.Box().Style(s.Width(wide), s.Height(high), s.NoShrink(true), ui.LivePose(ui.AnimatedPose{Scale: fit})).Children(content)
		})
}
