package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableToolbarOptions tune a TableToolbar.
type TableToolbarOptions struct {
	Search, Filters, Columns, Density string
	// Densities label compact, default and roomy.
	Densities [3]string
	// OnFilters and OnColumns hear the two buttons.
	OnFilters, OnColumns func()
}

// TableToolbar holds search, filters, columns and density.
func TableToolbar(label string, query *ui.Signal[string], d *ui.Signal[Density], o TableToolbarOptions) (root, filters, columns ui.Element) {
	if label == "" || query == nil || d == nil {
		panic("data: TableToolbar needs a label, a query and a density")
	}
	def(&o.Search, "Search")
	def(&o.Filters, "Filters")
	def(&o.Columns, "Columns")
	def(&o.Density, "Row density")
	root = ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Role(ui.RoleToolbar).Label(label)
	tool := func(name, icon string, hear func()) ui.Element {
		return kit.OnClick(labeled(name, icon).Style(edge), sound.Tap, func() {
			kit.Log("TableToolbar", "tool", "name", name)
			if hear != nil {
				hear()
			}
		})
	}
	root.Children(func() {
		ui.SearchField(query).Label(o.Search).Style(rest).OnChange(func() {
			root.SetChanged()
			kit.Log("TableToolbar", "searched", "length", len([]rune(query.Peek())))
		})
		filters = tool(o.Filters, "list-filter", o.OnFilters)
		columns = tool(o.Columns, "columns-3", o.OnColumns)
		DensitySwitch(o.Density, d, DensitySwitchOptions{Names: o.Densities}).OnChange(func() { root.SetChanged() })
	})
	return root, filters, columns
}
