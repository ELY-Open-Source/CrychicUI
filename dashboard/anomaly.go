package dashboard

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnomalyOptions word the card; Flagged takes the count.
type AnomalyOptions struct{ Title, Flagged string }

// flagged is a point out of line and its index.
type flagged struct {
	Point
	index int
}

// readings is a series, its heights and its flags.
type readings struct {
	points []Point
	ys     []float32
	flags  []int
}

var flagBase = s.Of(across, s.Gap(8), s.Padding(6, 8))

// Anomaly charts a series with flagged points pulsing and listed.
func Anomaly[V ui.ListValue[Point], F ui.ListValue[int]](points V, flags F, o AnomalyOptions) ui.Element {
	def(&o.Title, "Anomalies")
	def(&o.Flagged, "%d flagged")
	readPoints, readFlags := items[Point](points), items[int](flags)
	now := ui.NewMemoFunc(func() readings {
		v := readings{points: readPoints(), flags: readFlags()}
		if len(v.points) < 2 || len(v.flags) == 0 {
			panic("dashboard: Anomaly needs two points and a flag")
		}
		for i, index := range v.flags {
			if index < 0 || index >= len(v.points) || slices.Index(v.flags, index) != i {
				panic(fmt.Sprintf("dashboard: Anomaly flag %d must be a unique point index", index))
			}
		}
		v.ys = heights("Anomaly", v.points)
		return v
	}, nil)
	list := listed(func() []flagged {
		var all []flagged
		for _, index := range now.Get().flags {
			all = append(all, flagged{now.Get().points[index], index})
		}
		return all
	}, func(f flagged) string { return strconv.Itoa(f.index) }, fmt.Sprintf("dashboard: Anomaly %q", o.Title), func([]flagged) {})
	number := numbers()
	return card().Children(func() {
		kit.CardHead("radar", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Flagged, len(now.Get().flags)) }, s.Palette.Danger)
		})
		stack(tightBox).Children(func() {
			anomalyChart(o.Title, now)
			stack(s.Gap(2)).Children(func() {
				arrive := kit.Stagger()
				list.each(func(_ string, flag func() flagged, _ func() int) {
					row := ui.Box().BaseStyle(flagBase).Style(filled, s.Radius(kit.Radius(1)), s.Background(s.Palette.Danger.Alpha(0.06)))
					arrive(row).Children(func() {
						glyph("triangle-alert", 14).Style(s.TextColor(s.Palette.Danger))
						ui.Text(func() string { return flag().Label }).Style(rem(0.8), bold, restLine)
						kit.Numeric(func() string { return number(flag().Value) }).Style(rem(0.8), kept)
					})
				})
			})
		})
	})
}

// anomalyChart is the line with a pulsing dot per flag.
func anomalyChart(name string, now *ui.Memo[readings]) {
	const units = 28
	chart := plot(always(name), units)
	draw, phase := drawIn(800*time.Millisecond), ui.Loop(1400*time.Millisecond, ui.Linear)
	chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u, k, beat := r.H/units, draw.Peek(), phase.Peek()
		line, area, at := trace(r, 3*u, now.Peek().ys)
		p.FillPath(&area, s.Palette.Accent.Alpha(0.1*k))
		p.StrokePath(line.Trim(0, k), u/2, s.Palette.Accent)
		for _, index := range now.Peek().flags {
			x, y := at(index)
			disc(p, x, y, 2*(1.5*u+2*u*beat), s.Palette.Danger.Alpha(0.3*(1-beat)*k))
			disc(p, x, y, 2.5*u, s.Palette.Danger.Alpha(k))
		}
	}))
	repaint(chart, now.Get)
	repaint(chart, draw.Get)
	repaint(chart, phase.Get)
}
