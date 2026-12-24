package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Board scrolls fixed-width columns sideways; columns slide in.
func Board[T any, K comparable, V ui.ListValue[T]](columns V, key func(T) K, column func(T)) ui.Element {
	need("Board", "columns", columns)
	need("Board", "column", column)
	read, wide := kit.List[T](columns), kit.Rem(18)
	return ui.ScrollView().Style(sideways, s.Width(s.Fill)).Focusable().Label("Board").Children(func() {
		ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(12), s.Padding(4)).Children(func() {
			each("Board", columns, key, func(it T) {
				b := ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).
					Style(s.Width(wide), s.Radius(kit.Radius(1)), s.Background(s.Palette.Surface))
				delay := time.Duration(index(ui.Untrack(read), key, it)) * 50 * time.Millisecond
				kit.Arrive(b, kit.From{X: 16, Fade: 1}, delay).Children(func() { column(it) })
			})
		})
	})
}
