package devtools

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Metric is one named series; Lower marks lower as better.
type Metric struct {
	Name, Unit string
	Points     []float64
	Lower      bool
}

// change is in percent; ok is false from zero.
func (m Metric) change() (pct float64, ok bool) {
	first := m.Points[0]
	return (m.last() - first) / math.Abs(first) * 100, first != 0
}

func (m Metric) last() float64 { return m.Points[len(m.Points)-1] }

// MetricsOptions format the change; Change takes a signed percent.
type MetricsOptions struct{ Change string }

// Metrics shows metric charts in a grid.
func Metrics[V ui.ListValue[Metric]](metrics V, o MetricsOptions) ui.Element {
	read, name := listed[Metric](metrics), func(m Metric) string { return m.Name }
	now := checked(func() []Metric {
		all := read()
		if len(all) == 0 {
			panic("devtools: Metrics needs metrics")
		}
		for _, m := range all {
			if len(m.Points) < 2 {
				panic(fmt.Sprintf("devtools: Metrics %q needs at least two points", m.Name))
			}
			bounds("Metrics "+m.Name, m.Points)
			if pct, ok := m.change(); ok && !finite(pct) {
				panic(fmt.Sprintf("devtools: Metrics %q change overflows", m.Name))
			}
		}
		unique("Metrics", column(all, name))
		return all
	})
	def(&o.Change, "%+.4g%%")
	inks := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		rows(now.Get, name, func(k string, m func() Metric) {
			at := place(now.Get, name, k)
			ink := func() s.Color { return inks[max(0, at())%len(inks)] }
			box := ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(s.MinWidth(0), s.Radius(kit.Radius(1.5)),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background))
			arrive(box).Children(func() { metricCard(k, m, ink, o) })
		})
	})
}

// metricCard is one metric's value, change and line.
func metricCard(name string, m func() Metric, ink func() s.Color, o MetricsOptions) {
	kit.Muted(name).Style(rem(0.75), bold, fullLine)
	ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
		kit.Numeric(func() string { return strconv.FormatFloat(m().last(), 'g', 4, 64) }).Style(rem(1.3), bold, kept)
		ui.Box().BaseStyle(s.Padding(0, 0, 2, 0)).Style(flexible).Children(func() {
			of := func() string { return m().Unit }
			given(of, func() { kit.Muted(of).Style(rem(0.75), fullLine) })
		})
		ui.Show(func() bool { _, ok := m().change(); return ok }, func() {
			pct := func() float64 { v, _ := m().change(); return v }
			kit.Chip(func() string { return fmt.Sprintf(o.Change, pct()) }, func() s.Color {
				switch v := pct(); {
				case v == 0:
					return s.Palette.TextMuted
				case v > 0 != m().Lower:
					return s.Palette.Success
				}
				return s.Palette.Danger
			})
		})
	})
	chart(name, 48, 700*time.Millisecond, 1.0/24, 0.12, func() ([]float64, float64, float64) {
		lo, hi := bounds("Metrics "+name, m().Points)
		return m().Points, lo, hi
	}, ink)
}
