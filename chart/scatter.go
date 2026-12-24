package chart

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Point is a named place; Size scales a bubble.
type Point struct {
	Name       string
	X, Y, Size float64
}

// ScatterOptions tune a Scatter.
type ScatterOptions = LineOptions

// Scatter places points on two axes.
func Scatter[P ui.ListValue[Point]](label string, points P, at *ui.Signal[int], o ScatterOptions) ui.Element {
	return dots(label, list[Point](points), at, o, false, "Scatter")
}

// dots places points, sized by Size when sized.
func dots(label string, read func() []Point, at *ui.Signal[int], o LineOptions, sized bool, comp string) ui.Element {
	def(&o.Format, "%g")
	return marked{comp: comp, h: o.Height, lines: grid, dim: 0.3, ink: func(t *ui.Theme, sp spot, _ []float64, _ float32) s.Color {
		return tone(t, sp.tint).Alpha(0.75)
	}}.show(label, at, func() board {
		points := read()
		var names []string
		var xs, ys []float64
		top := 0.0
		for _, pt := range points {
			finite(comp, label, pt.X, pt.Y, pt.Size)
			if pt.Size < 0 {
				panic(fmt.Sprintf("chart: %s %q sizes must not be negative", comp, label))
			}
			names, xs, ys = append(names, pt.Name), append(xs, pt.X), append(ys, pt.Y)
			top = max(top, pt.Size)
		}
		named(comp, label, names)
		b := board{n: len(points)}
		x, y := mc.NewLinear(extent(xs...)).Nice(5), mc.NewLinear(extent(ys...)).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks(5)
		for i, pt := range points {
			size := float32(3)
			if sized && top > 0 {
				size += 9 * float32(math.Sqrt(pt.Size/top))
			}
			b.dot(pt.Name, fmt.Sprintf("%s: "+o.Format+", "+o.Format, pt.Name, pt.X, pt.Y), i, i%4, x.At(pt.X), y.At(pt.Y), size)
		}
		return b
	})
}
