package chart

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// RingsOptions tune a Rings; Format takes a percent.
type RingsOptions = PieOptions

// Rings draws progress rings; vs run 0 to 1.
func Rings[N ui.ListValue[string], V ui.ListValue[float64]](label string, names N, vs V, at *ui.Signal[int], o RingsOptions) ui.Element {
	def(&o.Format, "%.0f%%")
	readNames, nums := list[string](names), list[float64](vs)
	data := laid("Rings", label, at, amounts.count, func() amounts {
		d := amounts{names: readNames(), vs: nums()}
		values("Rings", label, d.names, d.vs)
		for _, v := range d.vs {
			if v < 0 || v > 1 {
				panic(fmt.Sprintf("chart: Rings %q values must run 0 to 1", label))
			}
		}
		return d
	})
	return arcs[amounts]{full: 2 * math.Pi, share: 0.7, thick: 0.78, rest: func(now scene, i int) s.Color { return tone(now.t, i).Alpha(0.15) },
		sweep: func(_ amounts, now scene, i int) float64 { return 2 * math.Pi * nth(now.rows[0], i) },
	}.wheel(wheel[amounts]{label: label, comp: "Rings", st: newStage(data, at, amounts.sheet), n: amounts.count, w: side("Rings", label, o.Size, 56),
		describe: func(d amounts, i int) string { return d.names[i] + ": " + fmt.Sprintf(o.Format, 100*d.vs[i]) },
	}).chart(func(d amounts) []string { return d.names })
}

// arcs draws a ring per part, the first outermost.
type arcs[D any] struct {
	full float64
	// share is the rings' part of the radius.
	share, thick float32
	rest         func(now scene, i int) s.Color
	sweep        func(d D, now scene, i int) float64
}

// wheel gives w the rings as its parts.
func (a arcs[D]) wheel(w wheel[D]) wheel[D] {
	ring := func(d D, now scene, i int) (lo, hi float32) {
		outer := now.w/2 - now.t.Space(1)
		width := outer * a.share / float32(w.n(d))
		hi = outer - width*float32(i)
		return hi - width*a.thick, hi
	}
	w.hit = func(d D, now scene, x, y float32) int {
		r := radius(x, y)
		for i := range w.n(d) {
			if lo, hi := ring(d, now, i); r >= lo && r <= hi && turn(x, y) <= a.sweep(d, now, i)*float64(now.g) {
				return i
			}
		}
		return -1
	}
	w.draw = func(p *ui.Painter, r ui.Rect, d D, now scene) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		for i := range w.n(d) {
			lo, hi := ring(d, now, i)
			p.FillPath(mc.Sector(cx, cy, lo, hi, mc.Slice{End: a.full}), a.rest(now, i))
			p.FillPath(mc.Sector(cx, cy, lo, hi, mc.Slice{End: a.sweep(d, now, i) * float64(now.g)}), now.lit(now.faded(tone(now.t, i), i, 0.4), i))
		}
	}
	return w
}
