package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShimmerButton sweeps a sheen across itself in a loop.
func ShimmerButton[L ui.StringValue](label L, onClick func()) ui.Element {
	b := textButton("ShimmerButton", label, sound.Tap, onClick).Style(surface, s.Overflow(s.Clip))
	phase := ui.Keyframes([]ui.Keyframe{{}, {At: 1400 * time.Millisecond, Value: 1}}, drawn)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		clear, sheen := t.Resolve(t.Accent).Alpha(0), t.Resolve(t.AccentText).Alpha(0.18)
		kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			w := r.W / 3
			g := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{{Color: clear}, {Color: sheen, At: 0.5}, {Color: clear, At: 1}}}
			p.FillGradient(ui.Rect{X: r.X - w + (r.W+2*w)*phase.Peek(), Y: r.Y, W: w, H: r.H}, g, 0)
		})(p, r)
	})
	repaints(b, phase)
	return b.Children(func() { words(label) })
}
