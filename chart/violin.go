package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// ViolinOptions tune a Violin.
type ViolinOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a group: name, median, count.
	Tip string
}

// steps is how many heights a violin samples.
const steps = 32

// Violin mirrors each group's density.
func Violin[G ui.ListValue[Group]](label string, groups G, at *ui.Signal[int], o ViolinOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: median %s, %d values")
	read := list[Group](groups)
	data := laid("Violin", label, at, func(b board) int { return b.n }, func() board {
		groups := read()
		names, all := sample("Violin", label, groups)
		lo, hi := mc.Extent(all...)
		if hi == lo {
			lo, hi = lo-1, hi+1
		}
		levels := make([]float64, steps)
		for i := range levels {
			levels[i] = lo + (hi-lo)*float64(i)/(steps-1)
		}
		dens := make([][]float64, len(groups))
		top := 0.0
		for i, g := range groups {
			dens[i] = density(g.Values, levels)
			for _, d := range dens[i] {
				top = max(top, d)
			}
		}
		b := board{n: len(groups)}
		x, y := mc.NewBand(names...).Padding(0.2, 0.1), mc.NewLinear(lo, hi).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		// A row: x, half width, median, ends, densities.
		for i, g := range groups {
			med := quartiles(g.Values)[2]
			b.notes = append(b.notes, fmt.Sprintf(o.Tip, names[i], fmt.Sprintf(o.Format, med), len(g.Values)))
			row := []float64{float64(x.At(i)), float64(x.Width() / 2), float64(y.At(med)), float64(y.At(lo)), float64(y.At(hi))}
			for _, d := range dens[i] {
				row = append(row, d/top)
			}
			b.put(fmt.Sprint(i), row...)
		}
		return b
	})
	st := newStage(data, at, func(b board) sheet { return b.places })
	return traced(label, "Violin", o.Height, st, func(b board) []float32 { return b.places.column(0) },
		func(b board, i int) string { return nth(b.notes, i) }, drawViolins, nil)
}

func drawViolins(p *ui.Painter, r ui.Rect, b board, now scene) {
	grid(p, r, b.axes)
	for i, v := range now.rows {
		mid, half := mc.X(r, float32(v[0])), float32(v[1])*r.W*now.g
		y := func(k int) float32 { return mc.Y(r, float32(v[3]+(v[4]-v[3])*float64(k)/(steps-1))) }
		var path ui.Path
		path.MoveTo(mid+half*float32(v[5]), y(0))
		for k := 1; k < steps; k++ {
			path.LineTo(mid+half*float32(v[5+k]), y(k))
		}
		for k := steps - 1; k >= 0; k-- {
			path.LineTo(mid-half*float32(v[5+k]), y(k))
		}
		path.Close()
		p.FillPath(&path, now.faded(tone(now.t, i), i, 0.4).Alpha(0.7))
		med := mc.Y(r, float32(v[2]))
		p.Line(mid-half/3, med, mid+half/3, med, 2, s.Palette.Background)
	}
}
