package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LatencyOptions word the card.
type LatencyOptions struct{ Title, P50, P95, P99 string }

var (
	stagesBase = s.Of(across, s.Gap(8))
	stageBase  = s.Of(s.Gap(2), s.Padding(10))
	// latencyInks color p50, p95 and p99.
	latencyInks = [3]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
)

// Latency shows three percentiles on tiles and a scale.
func Latency[A, B, C ui.FloatValue](p50 A, p95 B, p99 C, o LatencyOptions) ui.Element {
	def(&o.Title, "Latency")
	def(&o.P50, "p50")
	def(&o.P95, "p95")
	def(&o.P99, "p99")
	reads := [3]func() float64{num(p50), num(p95), num(p99)}
	now := ui.NewMemo(func() [3]float64 {
		v := [3]float64{reads[0](), reads[1](), reads[2]()}
		if v[0] < 0 || v[1] < v[0] || v[2] < v[1] || !finite(v[0]) || !finite(v[1]) || !finite(v[2]) {
			panic("dashboard: Latency needs finite p50 ≤ p95 ≤ p99 of zero or more")
		}
		return v
	})
	return card().Children(func() {
		kit.CardHead("timer", o.Title, nil)
		stack(bodyBase).Children(func() {
			ui.Box().BaseStyle(stagesBase).Style(filled).Children(func() {
				arrive := kit.Stagger()
				for i, name := range [...]string{o.P50, o.P95, o.P99} {
					box := ui.Column().BaseStyle(stageBase).Style(share, s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface))
					arrive(box).Children(func() {
						ui.Box().BaseStyle(across, s.Gap(6)).Children(func() {
							ui.Box().BaseStyle(s.Size(8)).Style(kept, pill, s.Background(latencyInks[i]))
							kit.Muted(name).Style(rem(0.75), bold, kept)
						})
						kit.Numeric(func() string { return duration(now.Get()[i]) }).Style(rem(1.1), bold, fullLine)
					})
				}
			})
			latencyScale(o.Title, now)
		})
	})
}

// latencyScale marks the percentiles along a track up to p99.
func latencyScale(name string, now *ui.Memo[[3]float64]) {
	track := plot(always(name), 5)
	var xs [3]*ui.Animated
	for i := range xs {
		xs[i] = ui.AnimateTo(func() float32 {
			v := now.Get()
			if v[2] == 0 {
				return 0
			}
			return float32(v[i] / v[2])
		}, ui.Smooth)
		repaint(track, xs[i].Get)
	}
	track.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u, y := r.H/5, r.Y+r.H/2
		p.Fill(ui.Rect{X: r.X, Y: y - u/2, W: r.W, H: u}, s.Palette.SurfaceHover, 999)
		p.Fill(ui.Rect{X: r.X, Y: y - u/2, W: r.W * xs[0].Peek(), H: u}, s.Palette.Success.Alpha(0.5), 999)
		for i, x := range xs {
			knob(p, r, x.Peek(), 3*u, 1.5*u, latencyInks[i])
		}
	}))
}

// knob is a ringed dot at share x of r.
func knob(p *ui.Painter, r ui.Rect, x, d, pad float32, ink s.Color) {
	cx, cy := r.X+pad+(r.W-2*pad)*x, r.Y+r.H/2
	disc(p, cx, cy, d, s.Palette.Background)
	disc(p, cx, cy, 2*d/3, ink)
}

// duration writes milliseconds, switching to seconds from one second.
func duration(ms float64) string {
	if ms >= 1000 {
		return fmt.Sprintf("%.2f s", ms/1000)
	}
	return fmt.Sprintf("%.0f ms", ms)
}
