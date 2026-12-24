package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Cluster wraps items aligned Start, Center or End; items glide.
func Cluster[T any, K comparable, A s.AlignmentValue, V ui.ListValue[T]](align A, items V, key func(T) K, item func(T)) ui.Element {
	need("Cluster", "align", align)
	need("Cluster", "items", items)
	need("Cluster", "item", item)
	read := func() s.Alignment {
		switch x := any(align).(type) {
		case func() s.Alignment:
			return x()
		case ui.Reader[s.Alignment]:
			return x.Get()
		}
		return any(align).(s.Alignment)
	}
	return ui.Box().BaseStyle(rowed, s.Wrap(true), s.Gap(8)).Style(s.Width(s.Fill), s.Justify(func() s.Alignment {
		at := read()
		if at != s.Start && at != s.Center && at != s.End {
			panic("layout: Cluster align must be Start, Center or End")
		}
		return at
	})).Children(func() {
		each("Cluster", items, key, func(it T) {
			ui.Box().Style(ui.Animate(&ui.Transition{Animation: brisk, Position: true})).Children(func() { item(it) })
		})
	})
}
