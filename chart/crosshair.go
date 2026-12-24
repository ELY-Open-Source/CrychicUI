package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// CrosshairOptions tune a Crosshair.
type CrosshairOptions = LineOptions

var readBase = s.Of(s.Padding(1, 4))

// Crosshair crosses the hovered point, reading values.
func Crosshair[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o CrosshairOptions) ui.Element {
	def(&o.Format, "%g")
	return lines(label, list[string](labels), list[Series](series), at, look{curve: mc.CurveMonotone, h: o.Height, format: o.Format, comp: "Crosshair",
		over: func(st stage[lineData], hover func() int) {
			c, small := ui.Current(), kit.Rem(0.7)
			// The rules spring from point to point.
			level := newGlide(func() sheet {
				d, i := st.data.Get(), hover()
				if i < 0 {
					return sheet{}
				}
				var out sheet
				for k := range d.names {
					out.rows = append(out.rows, []float64{d.spread.rows[k][i]})
				}
				return out
			}, ui.Snappy)
			crossed := func() int {
				if hover() < 0 {
					return 0
				}
				return len(st.data.Get().names)
			}
			each(crossed, func(k int) {
				y := func() float32 { return float32(level.row(k, 1)[0]) }
				level32 := func() s.Length { return s.Percent(100 * (1 - y())) }
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(1), s.MarginTop(-0.5), s.Top(level32),
					s.Background(func() s.Color { return tone(c.Theme(), k).Alpha(0.5) }))
				anchor(func() (float32, float32) { return 0, y() }, s.Start, s.Center, func() {
					ui.Text(func() string { return fmt.Sprintf(o.Format, nth(nth(st.data.Get().vals, k), hover())) }).
						BaseStyle(readBase).Style(s.NoWrap(true), s.FontSize(small), s.FontWeight(s.Bold),
						s.Radius(kit.Radius(0.5)), s.Background(toned(k)), s.TextColor(s.Palette.AccentText))
				})
			})
		}})
}
