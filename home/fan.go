package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FanOptions word the fan; Speeds run from off to high.
type FanOptions struct {
	Room   string
	Speeds [4]string
}

var (
	bladesBase = s.Size(64, 64)
	speedsBase = s.Of(row, s.Gap(4), s.Padding(4))
	speedLook  = s.Of(share, pill, s.Background(s.Palette.SurfaceHover), s.Hover(s.Background(s.Palette.Background)),
		s.Checked(s.Background(s.Palette.Background)))
)

// Fan sets speed; its blades spin to match; cue Tick.
func Fan(name string, speed *ui.Signal[int], o FanOptions) ui.Element {
	text := fmt.Sprintf("home: Fan %q needs a speed of 0 to 3", name)
	if strings.TrimSpace(name) == "" || speed == nil {
		panic(text)
	}
	for i, s := range [...]string{"Off", "Low", "Medium", "High"} {
		def(&o.Speeds[i], s)
	}
	at := valid(speed.Get, func(v int) bool { return v >= 0 && v <= 3 }, text)
	root := card(cardBase).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(lineBase).Style(filled).Children(func() {
			fanBlades(at)
			heading(name, 0.92, 2, func() {
				status(6, 0.74, at.Get, o.Room, func(v int) (string, s.Color) {
					if v > 0 {
						return o.Speeds[v], s.Palette.Accent
					}
					return o.Speeds[v], s.Palette.TextMuted
				})
			})
		})
		ui.Row().BaseStyle(speedsBase).Style(filled, pill, s.Background(s.Palette.SurfaceHover)).Children(func() {
			for i, word := range o.Speeds {
				on := func() bool { return at.Get() == i }
				b := kit.Press(ui.ButtonBase().BaseStyle(row, s.Justify(s.Center), s.Padding(6, 4)).Style(speedLook).Label(word).Checked(on))
				b.OnClick(func() {
					if speed.Peek() == i {
						return
					}
					speed.Set(i)
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("Fan", "speed", "level", i)
				}).Children(func() {
					line(word, 0.74).Style(bold, filled, s.TextAlign(s.Center), s.TextColor(pick(on, s.Palette.Text, s.Palette.TextMuted)))
				})
			}
		})
	})
}

// fanBlades turn faster at a higher speed.
func fanBlades(speed *ui.Memo[int]) {
	on := func() bool { return speed.Get() > 0 }
	turn := spin(func() time.Duration {
		if v := speed.Get(); v > 0 {
			return time.Duration(1400/v) * time.Millisecond
		}
		return 0
	})
	ink := ui.AnimateColorTo(pick(on, s.Palette.Accent, s.Palette.TextMuted), ui.Snappy)
	plain, lit := always(s.Palette.SurfaceHover), mix(s.Palette.SurfaceHover, s.Palette.Accent, 0.1)
	blades := ui.Box().BaseStyle(bladesBase).Style(kept, pill, eased, s.Background(func() s.Color { return pick(on, lit, plain)()() }))
	blades.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2
		for i := range 3 {
			a := float64(turn.Peek())*2*math.Pi + float64(i)*2*math.Pi/3
			bx, by := cx+rr*0.42*float32(math.Sin(a)), cy-rr*0.42*float32(math.Cos(a))
			p.FillPath(ring(bx, by, rr*0.3), ink.Peek().Alpha(0.85))
		}
		p.FillPath(ring(cx, cy, rr*0.16), ink.Peek())
	}))
	repaint(blades, turn.Get)
	repaint(blades, ink.Get)
}
