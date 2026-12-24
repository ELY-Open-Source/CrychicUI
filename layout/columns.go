package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Columns gives each item an equal column; widths animate.
func Columns[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, item func(T)) ui.Element {
	need("Columns", "items", items)
	need("Columns", "item", item)
	read := kit.List[T](items)
	return ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(16)).Style(s.Width(s.Fill)).Children(func() {
		each("Columns", func() []T {
			all := read()
			if len(all) == 0 {
				panic("layout: Columns needs an item")
			}
			return all
		}, key, func(it T) {
			ui.Column().Style(gliding, equal).Children(func() { item(it) })
		})
	})
}
