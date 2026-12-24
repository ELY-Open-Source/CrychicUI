package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Responsive rows items at minWidth or wider, else stacks them.
func Responsive[T any, K comparable, N ui.FloatValue, V ui.ListValue[T]](minWidth N, items V, key func(T) K, item func(T)) ui.Element {
	need("Responsive", "minWidth", minWidth)
	need("Responsive", "items", items)
	need("Responsive", "item", item)
	read, root := number(minWidth), ui.Column().BaseStyle(s.Gap(12))
	size := root.Size()
	wide := ui.NewMemo(func() bool {
		least := read()
		if !finite(least) || least <= 0 {
			panic("layout: Responsive minWidth must be finite and positive")
		}
		return size.Get().Width >= least
	})
	return root.Style(s.Width(s.Fill), s.When(wide, s.Direction(s.Horizontal), s.Align(s.Start))).Children(func() {
		each("Responsive", items, key, func(it T) {
			ui.Column().Style(gliding, s.When(wide, equal)).Children(func() { item(it) })
		})
	})
}
