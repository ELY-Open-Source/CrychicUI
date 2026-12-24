package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AutoGrid fits as many columns as minWidth allows.
func AutoGrid[T any, K comparable, N ui.FloatValue, V ui.ListValue[T]](minWidth N, items V, key func(T) K, item func(T)) ui.Element {
	need("AutoGrid", "minWidth", minWidth)
	need("AutoGrid", "items", items)
	need("AutoGrid", "item", item)
	read := number(minWidth)
	root := ui.Box().BaseStyle(s.Gap(12)).Style(s.Width(s.Fill))
	size := root.Size()
	return root.Style(s.Columns(func() s.TrackList {
		low := read()
		if !finite(low) || low <= 0 {
			panic("layout: AutoGrid minWidth must be finite and positive")
		}
		if w := size.Get().Width; w > 0 {
			low = min(low, w)
		}
		return s.RepeatAutoFill(s.Fr(1).Min(low))
	})).Children(func() {
		each("AutoGrid", items, key, func(it T) {
			ui.Box().Style(gliding).Children(func() { item(it) })
		})
	})
}
