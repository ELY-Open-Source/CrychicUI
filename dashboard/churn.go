package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChurnOptions word the card; Change takes the point change.
type ChurnOptions struct {
	Title, Change string
	// Note follows; nil or empty shows none.
	Note func() string
}

// Churn shows the rate and trend; a rise reads red.
func Churn[R ui.FloatValue, V ui.ListValue[Point]](rate R, points V, o ChurnOptions) ui.Element {
	def(&o.Title, "Churn rate")
	def(&o.Change, "%+.1f pts")
	type loss struct {
		rate   float64
		points []Point
	}
	readRate, readPoints := num(rate), items[Point](points)
	now := ui.NewMemoFunc(func() loss {
		v := loss{readRate(), readPoints()}
		if v.rate < 0 || v.rate > 100 || !finite(v.rate) || len(v.points) < 2 {
			panic("dashboard: Churn needs a rate in [0,100] and two points")
		}
		for _, p := range v.points {
			if p.Value < 0 || p.Value > 100 {
				panic(fmt.Sprintf("dashboard: Churn point %q must be in [0,100]", p.Label))
			}
		}
		return v
	}, nil)
	all := func() []Point { return now.Get().points }
	change := func() float64 { return all()[len(all())-1].Value - all()[len(all())-2].Value }
	rising := func() bool { return change() > 0 }
	return card().Children(func() {
		kit.CardHead("user-minus", o.Title, func() {
			tone(func() string { return fmt.Sprintf(o.Change, change()) }, either(rising, s.Palette.Danger, s.Palette.Success),
				either(rising, "trending-up", "trending-down"))
		})
		stack(tightBox).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Children(func() {
				kit.Numeric(func() string { return fmt.Sprintf("%.1f%%", now.Get().rate) }).Style(rem(1.8), bold, kept)
				note(optional(o.Note), 0.75)
			})
			series(always("Churn"), always(o.Title), all, ui.NewAnimatedColor(s.Palette.Danger, ui.Snappy), 20)
			ends(func() string { return all()[0].Label }, func() string { return all()[len(all())-1].Label })
		})
	})
}
