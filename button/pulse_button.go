package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PulseButton pulses a ring until clicked.
func PulseButton[L ui.StringValue](label L, onClick func()) ui.Element {
	b := textBase("PulseButton", label).Style(surface)
	needs("PulseButton", label, "onClick", onClick)
	clicked := ui.NewSignal(false)
	phase := looping(func() bool { return !clicked.Get() }, time.Second, 1, drawn)
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if clicked.Peek() {
			return
		}
		pulse := phase.Peek() * 2
		if pulse > 1 {
			pulse = 2 - pulse
		}
		ring(p, r, 2+2*pulse, 0.2+0.5*pulse, p.Theme().Radius)
	})
	repaints(b, phase)
	return kit.OnClick(b, sound.Tap, func() {
		clicked.Set(true)
		b.Repaint()
		onClick()
	}).Children(func() { words(label) })
}

// ring outlines r grown by grow in the accent.
func ring(p *ui.Painter, r ui.Rect, grow, tint, radius float32) {
	p.Border(ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow}, s.Palette.Accent.Alpha(tint), 1, radius+grow)
}
