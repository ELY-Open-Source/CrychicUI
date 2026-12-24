package navigation

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// ViewSwitchOptions name the three views.
type ViewSwitchOptions struct {
	List, Grid, Board string
}

// ViewSwitch picks the view "list", "grid" or "board" by icon.
func ViewSwitch(label string, view *ui.Signal[string], o ViewSwitchOptions) ui.Element {
	def(&o.List, "List")
	def(&o.Grid, "Grid")
	def(&o.Board, "Board")
	items := []choice.SegmentItem{{ID: "list", Label: o.List, Icon: "list"}, {ID: "grid", Label: o.Grid, Icon: "layout-grid"},
		{ID: "board", Label: o.Board, Icon: "kanban"}}
	return choice.IconSegments(label, items, view).OnChange(func() {
		at := slices.IndexFunc(items, func(it choice.SegmentItem) bool { return it.ID == view.Peek() })
		kit.Log("ViewSwitch", "switched", "index", at)
	})
}
