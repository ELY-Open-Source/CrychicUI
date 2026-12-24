package chart

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// PolarAreaOptions tune a PolarArea.
type PolarAreaOptions = PieOptions

// PolarArea sizes equal wedges by value.
func PolarArea[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o PolarAreaOptions) ui.Element {
	def(&o.Format, "%g")
	readNames, nums := list[string](names), list[float64](vs)
	data := laid("PolarArea", label, at, amounts.count, func() amounts { return tally("PolarArea", label, readNames(), nums()) })
	reach := func(d amounts, now scene, i int) float32 {
		if d.top == 0 {
			return 0
		}
		return (now.w/2 - now.t.Space(1)) * float32(math.Sqrt(max(nth(now.rows[0], i), 0)/d.top)) * now.g
	}
	step := func(d amounts) float64 { return 2 * math.Pi / float64(len(d.vs)) }
	return wheel[amounts]{label: label, comp: "PolarArea", st: newStage(data, at, amounts.sheet), n: amounts.count,
		w: side("PolarArea", label, o.Size, 56),
		hit: func(d amounts, now scene, x, y float32) int {
			i := int(turn(x, y) / step(d))
			if i < len(d.vs) && radius(x, y) <= reach(d, now, i) {
				return i
			}
			return -1
		},
		describe: func(d amounts, i int) string { return fmt.Sprintf("%s: "+o.Format, d.names[i], d.vs[i]) },
		draw: func(p *ui.Painter, r ui.Rect, d amounts, now scene) {
			for i := range d.vs {
				part := mc.Slice{Start: float64(i) * step(d), End: float64(i+1) * step(d), Pad: 0.02}
				p.FillPath(mc.Sector(r.X+r.W/2, r.Y+r.H/2, 0, reach(d, now, i), part), now.lit(now.faded(tone(now.t, i).Alpha(0.85), i, 0.4), i))
			}
		},
	}.chart(func(d amounts) []string { return d.names })
}
