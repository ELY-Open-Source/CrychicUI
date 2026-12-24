package agent

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sparkBase = s.Of(centered, s.Size(18))

// AgentAvatar is an avatar whose ring pulses while working.
func AgentAvatar[N ui.StringValue, W ui.BoolValue](name N, image func() *ui.Bitmap, working W) ui.Element {
	need("AgentAvatar", "name", name)
	need("AgentAvatar", "working", working)
	called := filledText(str(name), `agent: AgentAvatar "" needs a name`)
	busy := flag(working)
	root := ui.Box().BaseStyle(s.Padding(5)).Style(hugged).Label(called).Role(ui.RoleImage)
	on := ui.AnimateTo(func() float32 { return unit(busy.Get()) }, ui.Smooth)
	turn, pulse := looping(busy.Get, 1600*time.Millisecond), looping(busy.Get, 1400*time.Millisecond)
	repaint(root, func() {
		on.Get()
		turn.Get()
		pulse.Get()
	})
	root.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		glow := float32(0)
		if busy.Peek() {
			glow = float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(pulse.Peek())))
		}
		side, k, t := min(r.W, r.H), on.Peek(), p.Theme()
		w := side * 0.06
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, side/2-w/2
		border, ink := t.Resolve(t.Border), t.Resolve(t.Accent)
		var ring, arc ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), w, border.Mix(ink.Alpha(0.3+0.4*glow), k))
		if k > 0 {
			p.Transform(ui.Rotation(360*turn.Peek()).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, 0.3*k), w, ink) })
		}
	}))
	return root.Children(func() {
		display.Avatar(called, image)
		badge := ui.Box().BaseStyle(sparkBase).Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), pill, s.Background(s.Palette.Accent),
			onAccent, s.BorderWidth(2), s.BorderColor(s.Palette.Background), ui.LivePose(ui.AnimatedPose{Scale: on}), ui.LiveOpacity(on))
		badge.Children(func() { ui.Icon(icon.Must("sparkles")).Style(s.Size(10)) })
	})
}
