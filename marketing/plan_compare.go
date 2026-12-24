package marketing

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cell is a plan's entry or its mark.
type Cell struct {
	Included bool
	Text     string
}

// ComparePlan is one column of the matrix.
type ComparePlan struct{ ID, Name string }

// CompareRow is one feature across the plans.
type CompareRow struct {
	ID, Feature string
	Cells       []Cell
}

// PlanCompareOptions word the matrix; Highlight tints a plan's ID.
type PlanCompareOptions struct{ Title, Highlight, Yes, No string }

var (
	compareCell = s.Of(s.MinWidth(80), s.Justify(s.Center), across)
	sideways    = s.Of(filled, s.Direction(s.Horizontal), s.Overflow(s.ScrollX))
	evenShare   = s.Of(s.Grow(1), s.Basis(0))
)

// PlanCompare is a feature matrix; it scrolls when narrow.
func PlanCompare(plans []ComparePlan, rows []CompareRow, o PlanCompareOptions) ui.Element {
	def(&o.Title, "Compare plans")
	def(&o.Yes, "Included")
	def(&o.No, "Not included")
	id := func(p ComparePlan) string { return p.ID }
	if len(plans) == 0 || len(plans) > 6 || len(rows) == 0 || o.Highlight != "" && !slices.Contains(column(plans, id), o.Highlight) {
		panic(fmt.Sprintf("marketing: PlanCompare %q needs 1 to 6 plans, rows and a highlight among the plans", o.Title))
	}
	distinct("PlanCompare", o.Title, plans, func(p ComparePlan) string { return p.Name }, id)
	for _, r := range rows {
		if len(r.Cells) != len(plans) {
			panic(fmt.Sprintf("marketing: PlanCompare row %q has %d cells for %d plans", r.Feature, len(r.Cells), len(plans)))
		}
	}
	distinct("PlanCompare", o.Title, rows, func(r CompareRow) string { return r.Feature }, func(r CompareRow) string { return r.ID })
	// Name column, plans with their gaps, then the insets.
	least := float32(144 + 84*len(plans) + 24)
	return card().Role(ui.RoleGroup).Children(func() {
		kit.CardHead("table-2", o.Title, nil)
		ui.ScrollView().Style(sideways).Focusable().Label(o.Title).Children(func() {
			ui.Column().BaseStyle(s.MinWidth(least), s.Padding(6, 12)).Style(s.Grow(1), kept).Role(ui.RoleTable).Label(o.Title).Children(func() {
				ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(4), s.Padding(6, 0)).Style(filled).Role(ui.RoleRow).Children(func() {
					ui.Box().BaseStyle(s.Width(144)).Style(kept).Role(ui.RoleColumnHeader)
					for _, p := range plans {
						ink := s.Palette.Text
						if p.ID == o.Highlight {
							ink = s.Palette.Accent
						}
						say(p.Name, 0.8, bold, evenShare, line, s.TextAlign(s.Center), s.TextColor(ink)).BaseStyle(s.MinWidth(80)).Role(ui.RoleColumnHeader)
					}
				})
				arrive := kit.Stagger()
				for i, r := range rows {
					rest, lit := s.Palette.SurfaceHover.Alpha(0), s.Palette.SurfaceHover.Alpha(0.5)
					if i%2 == 0 {
						rest, lit = lit, s.Palette.SurfaceHover
					}
					row := ui.Box().BaseStyle(across, s.Gap(4), s.Padding(8, 0)).Role(ui.RoleRow).
						Style(filled, s.Radius(kit.Radius(1)), snappy, s.Background(rest), s.Hover(s.Background(lit)))
					arrive(row).Children(func() { compareRow(r, o) })
				}
			})
		})
	})
}

// compareRow is a feature's name and its cells.
func compareRow(r CompareRow, o PlanCompareOptions) {
	say(r.Feature, 0.8, kept).BaseStyle(s.Width(144), s.Padding(0, 8)).Role(ui.RoleRowHeader)
	for _, x := range r.Cells {
		ui.Box().BaseStyle(compareCell).Style(evenShare).Role(ui.RoleCell).Children(func() {
			switch {
			case x.Text != "":
				say(x.Text, 0.78, bold, line)
			case x.Included:
				glyph("check", 16).Style(s.TextColor(s.Palette.Success)).Label(o.Yes)
			default:
				glyph("minus", 16).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6))).Label(o.No)
			}
		})
	}
}
