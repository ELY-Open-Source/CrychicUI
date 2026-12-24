package devtools

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FPSOptions word the meter; Target is the frame rate goal.
type FPSOptions struct {
	Unit, Low string
	Target    float64
}

// FPS shows the frame rate with its recent history.
func FPS[V ui.ListValue[float64]](history V, o FPSOptions) ui.Element {
	read := listed[float64](history)
	now := checked(func() []float64 {
		all := read()
		bounds("FPS", all)
		for _, v := range all {
			if v < 0 {
				panic(fmt.Sprintf("devtools: FPS rate %v is negative", v))
			}
		}
		return all
	})
	if !finite(o.Target) || o.Target < 0 {
		panic(fmt.Sprintf("devtools: FPS target %v is not a positive rate", o.Target))
	}
	if o.Target == 0 {
		o.Target = 60
	}
	def(&o.Unit, "fps")
	def(&o.Low, "%d dropped")
	ink := func(v float64) s.Color {
		switch {
		case v >= o.Target*0.9:
			return s.Palette.Success
		case v >= o.Target*0.5:
			return s.Palette.Warning
		}
		return s.Palette.Danger
	}
	last := func() float64 { return now.Get()[len(now.Get())-1] }
	dropped := func() (n int) {
		for _, v := range now.Get() {
			if v < o.Target*0.9 {
				n++
			}
		}
		return n
	}
	return card(ui.RoleStatus, across, s.Gap(16), s.Padding(16)).Children(func() {
		ui.Column().Style(kept).Children(func() {
			tone := ui.AnimateColorTo(func() s.Color { return ink(last()) }, ui.Snappy)
			kit.Numeric(func() string { return strconv.FormatFloat(math.Round(last()), 'g', 4, 64) }).
				Style(rem(2), bold, kept, s.TextColor(tone.Get))
			kit.Muted(o.Unit).Style(rem(0.75), bold)
			ui.Show(func() bool { return dropped() > 0 }, func() {
				ui.Box().BaseStyle(s.Padding(4, 0, 0, 0)).Children(func() {
					kit.Chip(func() string { return fmt.Sprintf(o.Low, dropped()) }, s.Palette.Warning)
				})
			})
		})
		chart := ui.Box().BaseStyle(s.Height(72)).Style(flexible).Role(ui.RoleImage).Label(o.Unit)
		paints(chart, 0, func() { now.Get() }, func(p *ui.Painter, r ui.Rect) {
			all, half := now.Peek(), r.H/36
			top := o.Target
			for _, v := range all {
				top = max(top, v)
			}
			// Divide before the headroom factor so it cannot overflow.
			frac := func(v float64) float32 { return float32(v / top / 1.15) }
			w := r.W / float32(len(all))
			gap := min(half, w/4)
			for i, v := range all {
				h := r.H * frac(v)
				p.Fill(ui.Rect{X: r.X + float32(i)*w + gap/2, Y: r.Y + r.H - h, W: w - gap, H: h}, ink(v).Alpha(0.75), half)
			}
			ty := r.Y + r.H - r.H*frac(o.Target)
			p.Line(r.X, ty, r.X+r.W, ty, 1, s.Palette.TextMuted.Alpha(0.5))
		})
	})
}
