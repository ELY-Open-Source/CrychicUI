package chart

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// RadarOptions tune a Radar.
type RadarOptions = PieOptions

// radarData is a value per spoke and series.
type radarData struct {
	spokes, names []string
	vals          [][]float64
	top           float64
}

// Radar plots series on spokes; at picks a spoke.
func Radar[K ui.ListValue[string], S ui.ListValue[Series]](label string, spokes K, series S, at *ui.Signal[int], o RadarOptions) ui.Element {
	def(&o.Format, "%g")
	readSpokes, rows := list[string](spokes), list[Series](series)
	count := func(d radarData) int { return len(d.spokes) }
	data := laid("Radar", label, at, count, func() radarData {
		d := radarData{spokes: readSpokes()}
		d.vals, d.names = table("Radar", label, d.spokes, rows())
		for _, vs := range d.vals {
			for _, v := range vs {
				if v < 0 {
					panic(fmt.Sprintf("chart: Radar %q values must not be negative", label))
				}
				d.top = max(d.top, v)
			}
		}
		if len(d.spokes) < 3 || d.top == 0 {
			panic(fmt.Sprintf("chart: Radar %q needs three spokes and a value above zero", label))
		}
		return d
	})
	return wheel[radarData]{label: label, comp: "Radar", n: count, w: side("Radar", label, o.Size, 56), draw: drawRadar,
		st: newStage(data, at, func(d radarData) sheet { return sheet{rows: d.vals} }),
		hit: func(d radarData, now scene, x, y float32) int {
			if radius(x, y) > now.w/2-now.t.Space(8) {
				return -1
			}
			n := len(d.spokes)
			return int(math.Round(turn(x, y)/(2*math.Pi/float64(n)))) % n
		},
		describe: func(d radarData, i int) string {
			var parts []string
			for k, n := range d.names {
				parts = append(parts, n+" "+fmt.Sprintf(o.Format, d.vals[k][i]))
			}
			return d.spokes[i] + ": " + strings.Join(parts, ", ")
		},
	}.chart(func(d radarData) []string { return d.names })
}

func drawRadar(p *ui.Painter, r ui.Rect, d radarData, now scene) {
	cx, cy, n := r.X+r.W/2, r.Y+r.H/2, len(d.spokes)
	outer, step := now.w/2-now.t.Space(8), 2*math.Pi/float64(n)
	around := func(reach func(i int) float32) *ui.Path {
		var path ui.Path
		for i := range n {
			x, y := mc.Polar(cx, cy, reach(i), float64(i)*step)
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		return path.Close()
	}
	for _, k := range []float32{0.25, 0.5, 0.75, 1} {
		p.StrokePath(around(func(int) float32 { return outer * k }), 1, s.Palette.Border)
	}
	for i, name := range d.spokes {
		x, y := mc.Polar(cx, cy, outer, float64(i)*step)
		ink := s.Palette.Border
		if i == now.hot || i == now.at {
			ink = s.Palette.TextMuted
		}
		var spoke ui.Path
		p.StrokePath(spoke.MoveTo(cx, cy).LineTo(x, y), 1, ink)
		text := p.ShapeText(name, s.FontSize(now.t.Rem(0.7)), 0)
		// A name sits on a line of the theme's size.
		line := p.ShapeText(name, s.FontSize(now.t.FontSize), 0)
		x, y = mc.Polar(cx, cy, outer+now.t.Space(1)+text.Width/2, float64(i)*step)
		p.Text(text, x-text.Width/2, y-line.Height/2, s.Palette.TextMuted)
	}
	for k, vs := range now.rows {
		shape := around(func(i int) float32 { return outer * float32(max(vs[i], 0)/d.top) * now.g })
		p.FillPath(shape, tone(now.t, k).Alpha(0.2))
		p.StrokePath(shape, 2, tone(now.t, k))
	}
}
