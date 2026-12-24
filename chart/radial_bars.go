package chart

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadialBarsOptions tune a RadialBars.
type RadialBarsOptions = PieOptions

// RadialBars draws concentric arcs, the first outermost.
func RadialBars[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o RadialBarsOptions) ui.Element {
	def(&o.Format, "%g")
	readNames, nums := list[string](names), list[float64](vs)
	data := laid("RadialBars", label, at, amounts.count, func() amounts { return tally("RadialBars", label, readNames(), nums()) })
	const full = 1.5 * math.Pi
	return arcs[amounts]{full: full, share: 0.75, thick: 0.8, rest: func(now scene, _ int) s.Color { return now.t.Border.Alpha(0.6) },
		sweep: func(d amounts, now scene, i int) float64 {
			if d.top == 0 {
				return 0
			}
			return full * max(nth(now.rows[0], i), 0) / d.top
		},
	}.wheel(wheel[amounts]{label: label, comp: "RadialBars", st: newStage(data, at, amounts.sheet), n: amounts.count,
		w:        side("RadialBars", label, o.Size, 56),
		describe: func(d amounts, i int) string { return fmt.Sprintf("%s: "+o.Format, d.names[i], d.vs[i]) },
	}).chart(func(d amounts) []string { return d.names })
}
