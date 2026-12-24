package health

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CycleOptions word the ring; Period is bleeding days, default 5.
type CycleOptions struct {
	Title, Day, Next, Tomorrow string
	Phases                     [4]string
	Period                     int
}

// cycleDay is today in a cycle of length days.
type cycleDay struct{ day, length int }

// Cycle marks today on a ring of the cycle's days.
func Cycle[D, L ui.FloatValue](day D, length L, o CycleOptions) ui.Element {
	def(&o.Title, "Cycle")
	if o.Period == 0 {
		o.Period = 5
	}
	today, days := whole(day), whole(length)
	now := ui.NewMemo(func() cycleDay {
		v := cycleDay{today(), days()}
		if v.length < 21 || v.length > 45 || v.day < 1 || v.day > v.length || o.Period < 2 || o.Period > 8 {
			panic(fmt.Sprintf("health: Cycle %q needs 21 to 45 days, a day within it and 2 to 8 period days", o.Title))
		}
		return v
	})
	def(&o.Day, "Day %d")
	def(&o.Next, "Period in %d days")
	def(&o.Tomorrow, "Period tomorrow")
	for i, p := range [...]string{"Period", "Follicular", "Fertile", "Luteal"} {
		def(&o.Phases[i], p)
	}
	phase := func(d, length int) int {
		ovulation := length - 14
		switch {
		case d <= o.Period:
			return 0
		case d >= ovulation-5 && d <= ovulation+1:
			return 2
		case d < ovulation-5:
			return 1
		}
		return 3
	}
	phaseNow := func() int { return phase(now.Get().day, now.Get().length) }
	marks := [4]s.Color{s.Palette.Danger, s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	dayText := func() string { return fmt.Sprintf(o.Day, now.Get().day) }
	return card(stackBase, s.Align(s.Center)).Role(ui.RoleGroup).Children(func() {
		ui.Text(o.Title).Style(rem(0.9), bold, fullLine)
		wheel := ui.Box().BaseStyle(centered, s.Size(176)).Style(kept).Role(ui.RoleImage).Label(o.Title).
			Value(func() string { return dayText() + " " + o.Phases[phaseNow()] })
		grow := drawIn(900*time.Millisecond, 0)
		at := ui.AnimateTo(func() float32 { return float32(now.Get().day) }, ui.Smooth)
		ui.Effect(func() {
			now.Get()
			grow.Get()
			at.Get()
			wheel.Repaint()
		})
		wheel.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			const gap = 0.004
			length, w, u := now.Peek().length, r.W*0.1, r.W/44
			cx, cy, rr := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
			inks := [4]s.Color{s.Palette.Danger, s.Palette.SurfaceHover, s.Palette.Success,
				mixed(p.Theme(), s.Palette.SurfaceHover, s.Palette.Border, 0.5)}
			for d := 1; d <= length; d++ {
				a, b := float32(d-1)/float32(length), float32(d)/float32(length)
				if a >= grow.Peek() {
					break
				}
				p.StrokePath(ring(cx, cy, rr).Trim(a+gap, min(b, grow.Peek())-gap), w, inks[phase(d, length)])
			}
			th := 2 * math.Pi * (float64(at.Peek()) - 0.5) / float64(length)
			mx, my := cx+rr*float32(math.Sin(th)), cy-rr*float32(math.Cos(th))
			p.FillPath(ring(mx, my, w*0.75), s.Palette.Background)
			p.StrokePath(ring(mx, my, w*0.75), u/2, marks[phase(now.Peek().day, length)])
		}))
		wheel.Children(func() {
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Children(func() {
				kit.Numeric(dayText).Style(rem(1.4), bold, kept)
				ui.DynamicOn(phaseNow, func(at int) { kit.Arrive(kit.Chip(o.Phases[at], marks[at]), popping, 0) })
			})
		})
		kit.Muted(func() string {
			left := now.Get().length - now.Get().day + 1
			if left == 1 {
				return o.Tomorrow
			}
			return fmt.Sprintf(o.Next, left)
		}).Style(rem(0.8), filled, s.TextAlign(s.Center))
	})
}
