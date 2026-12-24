package dashboard

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CohortRow is one cohort, its size and retention by period.
type CohortRow struct {
	ID, Label string
	Size      int
	Values    []float64
}

// CohortOptions word the grid; Period and Users take numbers.
type CohortOptions struct{ Title, Period, Users string }

var (
	gridLine   = s.Of(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(2))
	cohortName = s.Of(s.Justify(s.Center), s.Width(88))
	cellBase   = s.Of(middle, s.Padding(6, 0), s.MinWidth(leastCell))
)

// leastCell is the least cell width, scaled in BaseStyle.
const leastCell = 44

// cell is a period of a cohort.
type cell struct {
	row string
	col int
}

// Cohort shades a retention grid; hover reads a cell.
func Cohort[V ui.ListValue[CohortRow]](cohorts V, o CohortOptions) ui.Element {
	def(&o.Title, "Retention")
	def(&o.Period, "Week %d")
	def(&o.Users, "%s users")
	list := listed(items[CohortRow](cohorts), func(r CohortRow) string { return r.ID }, fmt.Sprintf("dashboard: Cohort %q", o.Title), func(all []CohortRow) {
		if len(all) == 0 {
			panic("dashboard: Cohort needs rows")
		}
		for _, r := range all {
			if r.Size < 0 || len(r.Values) == 0 || len(r.Values) > 12 {
				panic(fmt.Sprintf("dashboard: Cohort %q needs a size of zero or more and 1–12 values", r.Label))
			}
			for _, v := range r.Values {
				if v < 0 || v > 1 || !finite(v) {
					panic(fmt.Sprintf("dashboard: Cohort %q values must be in [0,1]", r.Label))
				}
			}
		}
		unique("Cohort", column(all, func(r CohortRow) string { return r.Label }))
	})
	cols := ui.NewMemo(func() int {
		n := 0
		for _, r := range list.all.Get() {
			n = max(n, len(r.Values))
		}
		return n
	})
	over := ui.NewSignal(picked[cell]{})
	return card().Children(func() {
		kit.CardHead("grid-3x3", o.Title, nil)
		stack(tightBox).Children(func() {
			view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Focusable().Label(o.Title)
			view.Children(func() { cohortGrid(list, cols.Get, over, o) })
			kit.Muted(func() string {
				at := over.Get()
				if i := list.at(at.key.row); at.on && i >= 0 {
					if r := list.all.Get()[i]; at.key.col < len(r.Values) {
						return fmt.Sprintf("%s · %s · %s", r.Label, fmt.Sprintf(o.Period, at.key.col), percent(r.Values[at.key.col]))
					}
				}
				return " "
			}).ContentTransition(ui.ContentTransition{}).Style(rem(0.75), filled, s.MinWidth(0))
		})
	})
}

func cohortGrid(list rows[CohortRow], cols func() int, over *ui.Signal[picked[cell]], o CohortOptions) {
	c, number := ui.Current(), numbers()
	least := s.MinWidth(func() float32 { return c.Theme().Space(22 + 11.5*float32(cols())) })
	stack(s.Gap(2)).Style(least).Children(func() {
		ui.Box().BaseStyle(gridLine, s.Align(s.Center)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Width(88)).Style(kept)
			places(cols, func(j int) {
				kit.Muted(fmt.Sprintf(o.Period, j)).BaseStyle(s.MinWidth(leastCell)).
					Style(rem(0.65), s.Grow(1), s.Basis(0), s.TextAlign(s.Center), s.SingleLine(true))
			})
		})
		arrive := kit.Stagger()
		list.each(func(id string, row func() CohortRow, _ func() int) {
			arrive(ui.Box().BaseStyle(gridLine).Style(filled)).Children(func() {
				ui.Column().BaseStyle(cohortName).Style(kept).Children(func() {
					ui.Text(func() string { return row().Label }).Style(rem(0.75), bold, fullLine)
					kit.Muted(func() string { return fmt.Sprintf(o.Users, number(row().Size)) }).Style(rem(0.65), fullLine)
				})
				places(cols, func(j int) {
					ui.Show(func() bool { return j < len(row().Values) }, func() {
						last := 0.0
						cohortCell(cell{id, j}, func() float64 {
							// A cell on its way out keeps its value.
							if all := row().Values; j < len(all) {
								last = all[j]
							}
							return last
						}, over)
					}, func() { ui.Box().BaseStyle(s.MinWidth(leastCell)).Style(s.Grow(1), s.Basis(0)) })
				})
			})
		})
	})
}

// cohortCell is a share, shaded by it.
func cohortCell(key cell, value func() float64, over *ui.Signal[picked[cell]]) {
	box := ui.Box().BaseStyle(cellBase).Style(s.Grow(1), s.Basis(0), s.Radius(kit.Space(0.75)), s.BorderWidth(1),
		s.BorderColor(s.Palette.Text.Alpha(0)), s.Hover(s.BorderColor(s.Palette.Text.Alpha(0.6))), eased,
		s.Background(func() s.Color { return s.Palette.Accent.Alpha(0.08 + 0.82*float32(value())) }))
	pick(box, over, key)
	box.Children(func() {
		kit.Numeric(func() string { return percent(value()) }).Style(rem(0.7), kept,
			s.TextColor(either(func() bool { return value() > 0.55 }, s.Palette.AccentText, s.Palette.Text)))
	})
}
