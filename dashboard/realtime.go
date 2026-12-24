package dashboard

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RealtimeOptions word the card; History holds recent counts, oldest first.
type RealtimeOptions struct {
	Label string
	// Note follows; nil or empty shows none.
	Note func() string
	// History follows; nil or empty has no bars.
	History func() []int
}

// Realtime shows a live count; digits tick, the dot pulses.
func Realtime[N ui.FloatValue](count N, o RealtimeOptions) ui.Element {
	def(&o.Label, "Visitors now")
	type traffic struct {
		count, peak int
		past        []int
	}
	read, past := whole(count), optional(o.History)
	now := ui.NewMemoFunc(func() traffic {
		v := traffic{count: read(), past: past()}
		if v.count < 0 || len(v.past) > 60 {
			panic("dashboard: Realtime needs a count of zero or more and at most 60 history points")
		}
		v.peak = max(1, v.count)
		for _, h := range v.past {
			if h < 0 {
				panic("dashboard: Realtime history must not be negative")
			}
			v.peak = max(v.peak, h)
		}
		return v
	}, nil)
	number := numbers()
	return card(s.Gap(12), s.Padding(16)).Children(func() {
		line().Children(func() {
			pulse()
			kit.Muted(o.Label).Style(rem(0.85), restLine)
		})
		ui.Column().BaseStyle(s.Gap(2)).Children(func() {
			kit.Numeric(func() string { return number(now.Get().count) }).Style(rem(2.4), bold, kept)
			note(optional(o.Note), 0.75)
		})
		ui.Show(func() bool { return len(now.Get().past) > 0 }, func() {
			history(o.Label, 12, func() []float32 {
				v := now.Get()
				hs := make([]float32, len(v.past))
				for i, h := range v.past {
					hs[i] = float32(h) / float32(v.peak)
				}
				return hs
			}, ui.NewAnimated(1, ui.Smooth), func(i, n int) s.Color {
				if i == n-1 {
					return s.Palette.Success
				}
				return s.Palette.Success.Alpha(0.3)
			}, func(*ui.Painter, ui.Rect) {})
		})
	})
}

// pulse is a dot in a beating halo.
func pulse() {
	dot := ui.Box().BaseStyle(s.Size(16)).Style(kept)
	phase := ui.Loop(1400*time.Millisecond, ui.Linear)
	dot.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		beat := float32(0.5 + 0.5*math.Sin(2*math.Pi*float64(phase.Peek())))
		p.Fill(r, s.Palette.Success.Alpha(0.25*beat), 999)
		disc(p, r.X+r.W/2, r.Y+r.H/2, r.W/2, s.Palette.Success)
	}))
	repaint(dot, phase.Get)
}
