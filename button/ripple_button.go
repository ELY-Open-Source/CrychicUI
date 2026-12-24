package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var spread = []ui.Keyframe{{}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// RippleButton grows a ripple from the press point.
func RippleButton[L ui.StringValue](label L, onClick func()) ui.Element {
	b := textBase("RippleButton", label).Style(surface, s.Overflow(s.Clip))
	needs("RippleButton", label, "onClick", onClick)
	var from ui.Point
	pressed := false
	grown := ui.NewAnimated(1, ui.Animation{})
	b.OnPointer(func(ev ui.PointerEvent) {
		switch {
		case ev.Button != 0:
		case ev.Kind == ui.PointerPress:
			from, pressed = ui.Point{X: ev.X, Y: ev.Y}, true
		case ev.Kind != ui.PointerMove:
			pressed = ev.Kind == ui.PointerRelease && over(b, ev.X, ev.Y)
		}
	})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			if k := grown.Peek(); k < 1 {
				circle := (&ui.Path{}).Circle(r.X+from.X, r.Y+from.Y, max(r.W, r.H)*k)
				p.FillPath(circle, s.Palette.Accent.Alpha(0.25*(1-k)))
			}
		})(p, r)
	})
	repaints(b, grown)
	return kit.OnClick(b, sound.Tap, func() {
		if !pressed {
			r := b.LayoutBounds()
			from = ui.Point{X: r.W / 2, Y: r.H / 2}
		}
		pressed = false
		grown.Jump(0)
		grown.Play(spread)
		onClick()
	}).Children(func() { words(label) })
}
