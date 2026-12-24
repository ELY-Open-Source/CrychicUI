package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// RangeBandOptions tune a RangeBand.
type RangeBandOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a point: label, value, low, high.
	Tip string
}

// RangeBand draws a line inside a lo–hi band.
func RangeBand[L ui.ListValue[string], M, B, T ui.ListValue[float64]](label string, labels L, mid M, lo B, hi T, at *ui.Signal[int], o RangeBandOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: %s (%s–%s)")
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	names, mids, los, his := list[string](labels), list[float64](mid), list[float64](lo), list[float64](hi)
	data := laid("RangeBand", label, at, func(b board) int { return b.n }, func() board {
		labels, mid, lo, hi := names(), mids(), los(), his()
		values("RangeBand", label, labels, mid)
		if len(lo) != len(labels) || len(hi) != len(labels) {
			panic(fmt.Sprintf("chart: RangeBand %q needs a low and high per label", label))
		}
		finite("RangeBand", label, lo...)
		finite("RangeBand", label, hi...)
		for i := range mid {
			if lo[i] > mid[i] || mid[i] > hi[i] {
				panic(fmt.Sprintf("chart: RangeBand %q bands must hold the line", label))
			}
		}
		bottom, top := mc.Extent(append(append([]float64{}, lo...), hi...)...)
		if bottom == top {
			top = bottom + 1
		}
		b := board{n: len(labels)}
		x, y := mc.NewBand(labels...), mc.NewLinear(bottom, top).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i := range labels {
			b.notes = append(b.notes, fmt.Sprintf(o.Tip, labels[i], f(mid[i]), f(lo[i]), f(hi[i])))
			b.put(fmt.Sprint(i), float64(x.At(i)), float64(y.At(mid[i])), float64(y.At(lo[i])), float64(y.At(hi[i])))
		}
		return b
	})
	st := newStage(data, at, func(b board) sheet { return b.places })
	return traced(label, "RangeBand", o.Height, st, func(b board) []float32 { return b.places.column(0) },
		func(b board, i int) string { return nth(b.notes, i) }, func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			rows := sheet{rows: now.rows}
			xs := rows.column(0)
			p.FillPath(mc.Area(r, xs, rows.column(2), rows.column(3), mc.CurveMonotone), s.Palette.Accent.Alpha(0.18*now.g))
			p.StrokePath(mc.Line(r, xs, rows.column(1), mc.CurveMonotone).Trim(0, now.g), 2, s.Palette.Accent)
		}, func() {
			ui.Show(func() bool { return at.Get() >= 0 }, func() {
				ring(fixed(0), func() sheet {
					row := nth(data.Get().places.rows, at.Get())
					return sheet{rows: [][]float64{{nth(row, 0), nth(row, 1)}}}
				}, toned(0))
			})
		})
}
