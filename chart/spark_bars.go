package chart

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// SparkBarsOptions tune a SparkBars.
type SparkBarsOptions = SparklineOptions

// SparkBars are tiny bars without axes.
func SparkBars[V ui.ListValue[float64]](label string, vs V, o SparkBarsOptions) ui.Element {
	return spark(label, list[float64](vs), o, "SparkBars", func(p *ui.Painter, r ui.Rect, ys []float32, now scene) {
		w := r.W / float32(len(ys))
		for i, y := range ys {
			ink := s.Palette.Accent
			if i != now.hot {
				ink = ink.Alpha(0.6)
			}
			top := mc.Y(r, y*now.g)
			p.Fill(ui.Rect{X: r.X + w*float32(i) + 1, Y: top, W: w - 2, H: r.Y + r.H - top}, ink, 1)
		}
	})
}
