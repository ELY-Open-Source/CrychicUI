package geo

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ElevationOptions word the profile; High, Low and At format values.
type ElevationOptions struct {
	Title, High, Low, At string
	Imperial             bool
	Units                Units
}

// profile is a route's checked heights and their totals.
type profile struct {
	samples                    []float64
	length, lo, hi, gain, loss float64
}

// Elevation is a route's height profile; hover reads a point.
func Elevation[S ui.ListValue[float64], V ui.FloatValue](samples S, length V, o ElevationOptions) ui.Element {
	def(&o.Title, "Elevation")
	def(&o.High, "High %s")
	def(&o.Low, "Low %s")
	def(&o.At, "%s at %s")
	o.Units.fill()
	heights, long := items[float64](samples), num(length)
	now := checked(func() profile { return survey(o.Title, heights(), long()) })
	height := func(m float64) string {
		if o.Imperial {
			return fmt.Sprintf(o.Units.Feet, strconv.FormatFloat(math.Round(m*3.28084), 'f', 0, 64))
		}
		return fmt.Sprintf(o.Units.Meters, strconv.FormatFloat(math.Round(m), 'f', 0, 64))
	}
	return card(s.Gap(12), s.Padding(16)).Children(func() {
		ui.Box().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			tile(always("mountain"), always(s.Palette.Success), 9)
			ui.Text(o.Title).Style(rem(0.9), bold, rest)
		})
		ui.Box().BaseStyle(row, s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
			chip := func(mark, sign string, ink s.Color, m func() float64) {
				ui.Box().BaseStyle(badgeBase).Style(kept, pill, s.TextColor(ink), s.Background(ink.Alpha(0.12))).Children(func() {
					glyph(mark, 12)
					capped(ui.Text(func() string { return sign + height(m()) }), 56).Style(rem(0.72), bold)
				})
			}
			chip("trending-up", "+", s.Palette.Success, func() float64 { return now.Get().gain })
			chip("trending-down", "−", s.Palette.Danger, func() float64 { return now.Get().loss })
		})
		at := heightChart(o.Title, now)
		ui.Box().BaseStyle(row, s.Gap(12)).Style(filled, s.Wrap(true)).Children(func() {
			far := func(k float64) string { return span(now.Get().length*k, o.Imperial, o.Units) }
			ui.Show(func() bool { return at() >= 0 }, func() {
				kit.Numeric(func() string {
					i, all := max(0, at()), now.Get().samples
					return fmt.Sprintf(o.At, height(all[i]), far(float64(i)/float64(len(all)-1)))
				}).Style(rem(0.78), bold, rest, s.SingleLine(true))
			}, func() {
				note := func(text func() string) { capped(kit.Muted(text), 56).Style(rem(0.76)) }
				note(func() string { return fmt.Sprintf(o.High, height(now.Get().hi)) })
				note(func() string { return fmt.Sprintf(o.Low, height(now.Get().lo)) })
				ui.Box().Style(s.Grow(1))
				note(func() string { return far(1) })
			})
		})
	})
}

// survey checks a profile and adds up its climbs.
func survey(title string, samples []float64, length float64) profile {
	if len(samples) < 2 || len(samples) > 200 {
		panic(fmt.Sprintf("geo: Elevation %q needs 2 to 200 samples, got %d", title, len(samples)))
	}
	meters("Elevation", title, length)
	v := profile{samples: samples, length: length, lo: samples[0], hi: samples[0]}
	for i, h := range samples {
		if !(h >= -500 && h <= 9000) {
			panic(fmt.Sprintf("geo: Elevation %q needs heights from -500 to 9,000 m, got %v", title, h))
		}
		v.lo, v.hi = min(v.lo, h), max(v.hi, h)
		if i > 0 {
			v.gain += max(0, h-samples[i-1])
			v.loss += max(0, samples[i-1]-h)
		}
	}
	return v
}

// heightChart draws the profile and follows the hovered sample.
func heightChart(name string, now *ui.Memo[profile]) (at func() int) {
	hover := ui.NewSignal(-1)
	at = func() int {
		if i := hover.Get(); i < len(now.Get().samples) {
			return i
		}
		return -1
	}
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	chart := ui.Box().BaseStyle(s.Height(144)).Style(filled).Role(ui.RoleImage).Label(name)
	chart.OnHover(func(in bool) {
		if !in {
			hover.Set(-1)
		}
	}).OnPointerMove(func(x, _ float32) {
		n := len(now.Peek().samples)
		hover.Set(max(0, min(n-1, int(x/chart.LayoutBounds().W*float32(n)))))
	})
	chart.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) { drawHeights(p, r, now.Peek(), grow.Peek(), hover.Peek()) })(p, r)
	})
	repaint(chart, now.Get)
	repaint(chart, grow.Get)
	repaint(chart, hover.Get)
	return at
}

// drawHeights paints the profile up to grow, marking hover.
func drawHeights(p *ui.Painter, r ui.Rect, v profile, grow float32, hover int) {
	t, n, tall := p.Theme(), len(v.samples), max(v.hi-v.lo, 1)
	at := func(i int) (float32, float32) {
		x := r.X + r.W*float32(i)/float32(n-1)
		return x, r.Y + r.H - r.H*0.85*float32((v.samples[i]-v.lo)/tall)*grow - r.H*0.08
	}
	var area, line ui.Path
	area.MoveTo(r.X, r.Y+r.H)
	for i := range n {
		x, y := at(i)
		area.LineTo(x, y)
		if i == 0 {
			line.MoveTo(x, y)
		} else {
			line.LineTo(x, y)
		}
	}
	area.LineTo(r.X+r.W, r.Y+r.H).Close()
	p.FillPath(&area, t.Success.Alpha(0.16))
	p.StrokePath(&line, t.Space(0.5), t.Success)
	if hover >= 0 && hover < n {
		x, y := at(hover)
		p.Fill(ui.Rect{X: x - 0.5, Y: r.Y, W: 1, H: r.H}, t.Text.Alpha(0.35), 0)
		var dot ui.Path
		p.FillPath(dot.Circle(x, y, t.Space(1.25)), t.Success)
	}
}
