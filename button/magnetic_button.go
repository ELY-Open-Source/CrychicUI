package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// MagneticButton leans toward the pointer and springs back.
func MagneticButton[L ui.StringValue](label L, onClick func()) ui.Element {
	b := textButton("MagneticButton", label, sound.Tap, onClick)
	to := ui.NewSignal(ui.Point{})
	lean := func(x, y float32) {
		if !over(b, x, y) {
			to.Set(ui.Point{})
			return
		}
		r := b.LayoutBounds()
		to.Set(ui.Point{X: (x/r.W - 0.5) * 8, Y: (y/r.H - 0.5) * 8})
	}
	b.OnPointerMove(lean).OnHover(func(in bool) {
		if !in {
			to.Set(ui.Point{})
		}
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerMove {
			lean(ev.X, ev.Y)
		}
	})
	return b.Style(surface, ui.LivePose(ui.AnimatedPose{
		X: ui.AnimateTo(func() float32 { return to.Get().X }, ui.Snappy),
		Y: ui.AnimateTo(func() float32 { return to.Get().Y }, ui.Snappy),
	})).Children(func() { words(label) })
}
