package choice

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OptionGroupOptions tune an OptionGroup.
type OptionGroupOptions struct {
	// Row lays the options out side by side.
	Row bool
}

// OptionGroup is radios in a row or column.
func OptionGroup[V ui.ListValue[string]](label string, list V, selected *ui.Signal[string], o OptionGroupOptions) ui.Element {
	name := who("OptionGroup", label)
	items := options(name, list)
	oneOf(name+" needs a label and a valid selection", label, items, same, selected)
	var root ui.Element
	root = ui.RadioGroup(func() {
		ui.For(items, same, func(option string) {
			Option(option, option, selected).OnChange(func() { root.SetChanged() })
		})
	}).Label(label)
	if o.Row {
		root.BaseStyle(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(16))
	}
	return root
}
