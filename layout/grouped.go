package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Grouped joins rows with separators; row changes spring.
func Grouped[T any, K comparable, V ui.ListValue[T]](rows V, key func(T) K, row func(T)) ui.Element {
	need("Grouped", "rows", rows)
	need("Grouped", "row", row)
	read := kit.List[T](rows)
	first := func(k K) func() bool {
		return func() bool {
			all := read()
			return len(all) == 0 || key(all[0]) == k
		}
	}
	return ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(kit.Radius(1)), s.Overflow(s.Clip),
		s.Background(s.Palette.Background)).Children(func() {
		each("Grouped", rows, key, func(it T) {
			ui.Column().Style(ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}), folds, s.Width(s.Fill)).Children(func() {
				ui.Box().Style(hairs, s.NoShrink(true)).Hidden(first(key(it)))
				ui.Column().BaseStyle(s.Padding(8, 12)).Children(func() { row(it) })
			})
		})
	})
}
