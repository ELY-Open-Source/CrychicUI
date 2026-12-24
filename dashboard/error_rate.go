package dashboard

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorRateOptions word the card; History holds recent rates, oldest first.
type ErrorRateOptions struct {
	Title, Rate, Limit, Over, Within string
	// History follows; nil or empty shows the rate alone.
	History func() []float64
}

// failures is a rate, its limit and its bars.
type failures struct {
	rate, limit, peak float64
	past              []float64
}

// ErrorRate shows errors per minute against a limit line.
func ErrorRate[R, L ui.FloatValue](rate R, limit L, o ErrorRateOptions) ui.Element {
	def(&o.Title, "Error rate")
	def(&o.Rate, "errors per minute")
	def(&o.Limit, "Limit %.0f")
	def(&o.Over, "Over limit")
	def(&o.Within, "Within limit")
	readRate, readLimit, past := num(rate), num(limit), optional(o.History)
	now := ui.NewMemoFunc(func() failures {
		v := failures{rate: readRate(), limit: readLimit(), past: past()}
		if v.rate < 0 || v.limit <= 0 || !finite(v.rate) || !finite(v.limit) || len(v.past) > 60 {
			panic("dashboard: ErrorRate needs a rate of zero or more, a positive limit and at most 60 history points")
		}
		v.peak = max(v.rate, v.limit)
		for _, h := range v.past {
			if h < 0 || !finite(h) {
				panic("dashboard: ErrorRate history must be finite and not negative")
			}
			v.peak = max(v.peak, h)
		}
		if len(v.past) == 0 {
			v.past = []float64{v.rate}
		}
		return v
	}, nil)
	over := func() bool { return now.Get().rate > now.Get().limit }
	ink := either(over, s.Palette.Danger, s.Palette.Success)
	return card().Children(func() {
		kit.CardHead("bug", o.Title, func() { kit.Chip(either(over, o.Over, o.Within), ink) })
		stack(tightBox).Children(func() {
			ui.Box().BaseStyle(figureBase).Style(filled).Children(func() {
				kit.Numeric(func() string { return fmt.Sprintf("%.1f", now.Get().rate) }).Style(rem(1.8), bold, kept, s.TextColor(ink))
				kit.Muted(o.Rate).BaseStyle(s.Padding(0, 0, 4, 0)).Style(rem(0.8), restLine)
				kit.Muted(func() string { return fmt.Sprintf(o.Limit, now.Get().limit) }).BaseStyle(s.Padding(0, 0, 4, 0)).Style(rem(0.75), kept)
			})
			errorBars(o.Title, now)
		})
	})
}

// errorBars are the recent rates under a dashed limit.
func errorBars(name string, now *ui.Memo[failures]) {
	const units = 20
	history(name, units, func() []float32 {
		v := now.Get()
		hs := make([]float32, len(v.past))
		for i, h := range v.past {
			hs[i] = float32(h / v.peak)
		}
		return hs
	}, drawIn(700*time.Millisecond), func(i, _ int) s.Color {
		if v := now.Peek(); v.past[i] > v.limit {
			return s.Palette.Danger
		}
		return s.Palette.Accent.Alpha(0.5)
	}, func(p *ui.Painter, r ui.Rect) {
		y := r.Y + r.H - (r.H-1)*float32(now.Peek().limit/now.Peek().peak)
		dash := 1.5 * r.H / units
		for x := r.X; x < r.X+r.W; x += 2 * dash {
			p.Fill(ui.Rect{X: x, Y: y - 0.5, W: min(dash, r.X+r.W-x), H: 1}, s.Palette.Text, 0)
		}
	})
}
