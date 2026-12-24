package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterBarOptions tune a FilterBar.
type FilterBarOptions struct {
	// Clear names the clear-all button.
	Clear string
}

// FilterBar is filter chips with a clear-all.
func FilterBar[V ui.ListValue[string]](label string, options V, selected *ui.Signal[[]string], o FilterBarOptions) ui.Element {
	if selected == nil {
		panic(fmt.Sprintf("navigation: FilterBar %q needs a selection", label))
	}
	def(&o.Clear, "Clear all")
	root := ui.Row().BaseStyle(across, s.Gap(8)).Style(fill)
	return root.Children(func() {
		choice.FilterChips(label, options, selected).OnChange(func() {
			root.SetChanged()
			kit.Log("FilterBar", "filtered", "count", len(selected.Peek()))
		})
		ui.Show(func() bool { return len(selected.Get()) > 0 }, func() {
			ui.Box().Style(s.NoShrink(true), kit.Enter).Children(func() {
				button.Ghost(o.Clear, func() {
					selected.Set(nil)
					root.SetChanged()
					kit.Log("FilterBar", "cleared")
				})
			})
		})
	})
}
