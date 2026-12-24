package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Dropdown is a select whose popup scales in.
func Dropdown[V ui.ListValue[string]](label string, list V, selected *ui.Signal[string]) ui.Element {
	name := who("Dropdown", label)
	items := options(name, list)
	oneOf(name+" needs a label and a valid selection", label, items, same, selected)
	return selectOne(label, selected, selected.Get, func() { items() }, func() {
		kit.Log("Dropdown", "selected", "index", place(items(), same, selected.Peek()))
	}, func(p picks) {
		ui.For(items, same, func(option string) { p.option(option, option) })
	})
}
