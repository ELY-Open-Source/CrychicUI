package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoiceOrbOptions name the orb.
type VoiceOrbOptions struct {
	Label string
}

// VoiceOrb is an orb whose size follows a level.
func VoiceOrb[V ui.FloatValue](level V, o VoiceOrbOptions) ui.Element {
	now := valid(num(level), func(v float64) bool { return v >= 0 && v <= 1 }, func(v float64) string {
		return fmt.Sprintf("agent: VoiceOrb needs a level from 0 to 1, got %v", v)
	})
	def(&o.Label, "Voice level")
	root := ui.Box().BaseStyle(s.Size(96)).Style(kept).Role(ui.RoleMeter).Label(o.Label).Range(0, 1, now)
	size := ui.AnimateTo(func() float32 { return float32(now.Get()) }, ui.Bouncy)
	loop := ui.Loop(2400*time.Millisecond, ui.Linear)
	repaint(root, func() {
		size.Get()
		loop.Get()
	})
	return root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		at, breath := size.Peek(), float32(0.5+0.5*math.Sin(2*math.Pi*float64(loop.Peek())))
		cx, cy, full := r.X+r.W/2, r.Y+r.H/2, min(r.W, r.H)/2
		core := full * (0.34 + 0.18*at)
		for i, a := range []float32{0.08, 0.14, 0.22} {
			rad := core + (full-core)*(1-float32(i)/3)*(0.45+0.55*at) + 2*breath
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, s.Palette.Accent.Alpha(a), 999)
		}
		p.Fill(ui.Rect{X: cx - core, Y: cy - core, W: 2 * core, H: 2 * core}, s.Palette.Accent, 999)
		hi := core * 0.45
		p.Fill(ui.Rect{X: cx - core*0.5, Y: cy - core*0.6, W: hi, H: hi}, s.Palette.AccentText.Alpha(0.35), 999)
	}))
}
