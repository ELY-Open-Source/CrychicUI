package chart

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// YearHeatOptions tune a YearHeat.
type YearHeatOptions struct {
	// Cell is a day's side; zero gives the default.
	Cell float32
	// Format prints a count; "%g" when empty.
	Format string
	// Date is a Go layout; "Jan 2" default.
	Date string
}

// YearHeat shades a cell per day from start.
func YearHeat[V ui.ListValue[float64]](label string, start time.Time, counts V, at *ui.Signal[int], o YearHeatOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Date, "Jan 2")
	nums := list[float64](counts)
	data := laid("YearHeat", label, at, amounts.count, func() amounts {
		d := amounts{vs: nums()}
		if label == "" || len(d.vs) == 0 || len(d.vs) > 371 {
			panic("chart: YearHeat needs a label and 1 to 371 days")
		}
		finite("YearHeat", label, d.vs...)
		for _, v := range d.vs {
			if v < 0 {
				panic(fmt.Sprintf("chart: YearHeat %q counts must not be negative", label))
			}
			d.top = max(d.top, v)
		}
		return d
	})
	cell, gap := side("YearHeat", label, o.Cell, 3), kit.Space(0.5)
	lead := int(start.Weekday())
	cols := func(d amounts) int { return (lead + len(d.vs) + 6) / 7 }
	// Seven cells and six gaps fill the height.
	stepOf := func(now scene) (cell, step float32) {
		gap := now.t.Space(0.5)
		step = (now.h + gap) / 7
		return step - gap, step
	}
	root := ui.Column().BaseStyle(stack)
	return root.Children(func() {
		wheel[amounts]{label: label, comp: "YearHeat", st: newStage(data, at, amounts.sheet), n: amounts.count,
			w:    func() float32 { return float32(cols(data.Get()))*(cell()+gap()) - gap() },
			high: func() float32 { return 7*(cell()+gap()) - gap() },
			hit: func(d amounts, now scene, x, y float32) int {
				_, step := stepOf(now)
				x, y = x+now.w/2, y+now.h/2
				col, row := int(x/step), int(y/step)
				i := col*7 + row - lead
				if x < 0 || y < 0 || row > 6 || i < 0 || i >= len(d.vs) || float32(col) >= now.g*float32(cols(d)) {
					return -1
				}
				return i
			},
			describe: func(d amounts, i int) string {
				return start.AddDate(0, 0, i).Format(o.Date) + ": " + fmt.Sprintf(o.Format, d.vs[i])
			},
			draw: func(p *ui.Painter, r ui.Rect, d amounts, now scene) {
				cell, step := stepOf(now)
				for i, v := range now.rows[0] {
					k := i + lead
					if float32(k/7) >= now.g*float32(cols(d)) {
						continue
					}
					ink := now.t.Border.Alpha(0.5)
					if d.top > 0 && v > 0 {
						ink = now.t.Accent.Alpha(0.2 + 0.8*float32(v/d.top))
					}
					if now.at == i || i == now.hot {
						ink = ink.Mix(now.t.Text, 0.3)
					}
					p.Fill(ui.Rect{X: r.X + float32(k/7)*step, Y: r.Y + float32(k%7)*step, W: cell, H: cell}, ink, cell/4)
				}
			},
		}.build(root)
	})
}
