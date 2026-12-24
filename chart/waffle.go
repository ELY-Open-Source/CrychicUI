package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// WaffleOptions tune a Waffle.
type WaffleOptions = PieOptions

// Waffle fills a 10 by 10 grid by share.
func Waffle[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o WaffleOptions) ui.Element {
	def(&o.Format, "%g")
	readNames, nums := list[string](names), list[float64](vs)
	data := laid("Waffle", label, at, amounts.count, func() amounts {
		d := tally("Waffle", label, readNames(), nums())
		if d.sum == 0 {
			panic(fmt.Sprintf("chart: Waffle %q needs a value above zero", label))
		}
		return d
	})
	// owners is the part of each cell as shown now.
	owners := func(now scene) (out []int) {
		for i, k := range shares(now.rows[0], 100) {
			for range k {
				out = append(out, i)
			}
		}
		return out
	}
	cells := func(now scene) (cell, step float32) {
		gap := now.t.Space(0.75)
		cell = (now.w - 9*gap) / 10
		return cell, cell + gap
	}
	filled := func(k int, now scene) bool { return float32(k) < now.g*100 }
	return wheel[amounts]{label: label, comp: "Waffle", st: newStage(data, at, amounts.sheet), n: amounts.count, w: side("Waffle", label, o.Size, 56),
		hit: func(_ amounts, now scene, x, y float32) int {
			_, step := cells(now)
			x, y = x+now.w/2, y+now.w/2
			col, row := int(x/step), int(y/step)
			if x < 0 || y < 0 || col > 9 || row > 9 || !filled(row*10+col, now) {
				return -1
			}
			return owners(now)[row*10+col]
		},
		describe: func(d amounts, i int) string {
			return fmt.Sprintf("%s: "+o.Format+" (%d%%)", d.names[i], d.vs[i], shares(d.vs, 100)[i])
		},
		draw: func(p *ui.Painter, r ui.Rect, _ amounts, now scene) {
			cell, step := cells(now)
			for k, i := range owners(now) {
				ink := now.t.Border.Alpha(0.5)
				if filled(k, now) {
					ink = now.lit(now.faded(tone(now.t, i), i, 0.35), i)
				}
				p.Fill(ui.Rect{X: r.X + float32(k%10)*step, Y: r.Y + float32(k/10)*step, W: cell, H: cell}, ink, cell/4)
			}
		},
	}.chart(func(d amounts) []string { return d.names })
}
