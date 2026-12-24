package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ThresholdOptions tune a Threshold.
type ThresholdOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Limit words the limit line; it takes the value.
	Limit string
}

var limitBase = s.Of(s.Margin(0, 0, 2, 0))

// Threshold draws a line; points past limit turn danger.
func Threshold[L ui.ListValue[string], V ui.ListValue[float64], T ui.FloatValue](label string, labels L, vs V, limit T, at *ui.Signal[int], o ThresholdOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Limit, "Limit %s")
	nums, top := list[float64](vs), number(limit)
	words := func() string { return fmt.Sprintf(o.Limit, fmt.Sprintf(o.Format, top())) }
	one := func() []Series { return []Series{{Name: label, Values: nums()}} }
	return lines(label, list[string](labels), one, at, look{curve: mc.CurveMonotone, h: o.Height,
		format: o.Format, comp: "Threshold", says: words, also: func() []float64 { return []float64{top()} },
		over: func(st stage[lineData], _ func() int) {
			c, small := ui.Current(), kit.Rem(0.7)
			// The last row holds the limit's place.
			y := func() float32 { return float32(nth(st.shown.row(len(st.data.Get().spread.rows)-1, 1), 0)) }
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(1), s.MarginTop(-0.5),
				s.Top(func() s.Length { return s.Percent(100 * (1 - y())) }), s.Background(s.Palette.Danger.Alpha(0.6)))
			anchor(func() (float32, float32) { return 1, y() }, s.End, s.End, func() {
				ui.Text(words).BaseStyle(limitBase).
					Style(s.NoWrap(true), s.FontSize(small), s.TextColor(s.Palette.Danger))
			})
			each(func() int { return len(st.data.Get().labels) }, func(i int) {
				anchor(func() (x, y float32) {
					return nth(st.data.Get().xs, i), float32(nth(st.shown.row(0, 0), i))
				}, s.Center, s.Center, func() {
					ui.Box().BaseStyle(pinBase).Style(recolor, s.Radius(999), s.Background(func() s.Color {
						if t := c.Theme(); nth(nth(st.data.Get().vals, 0), i) > top() {
							return t.Danger
						}
						return tone(c.Theme(), 0)
					}))
				})
			})
		}})
}
