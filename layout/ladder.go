package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ladder alternates rows around a center line; rows rise.
func Ladder[T any, K comparable, V ui.ListValue[T]](rows V, key func(T) K, row func(T)) ui.Element {
	need("Ladder", "rows", rows)
	need("Ladder", "row", row)
	read := kit.List[T](rows)
	return ui.Column().Style(s.Width(s.Fill)).Children(func() {
		each("Ladder", rows, key, func(it T) {
			r := ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch))
			delay := time.Duration(index(ui.Untrack(read), key, it)) * 60 * time.Millisecond
			kit.Arrive(r, kit.From{Y: 8, Fade: 1}, delay).Children(func() {
				side := func(odd int) ui.Element {
					return ui.Column().BaseStyle(s.Padding(8, 12)).Style(equal).Children(func() {
						ui.Show(func() bool { return index(read(), key, it)%2 == odd }, func() { row(it) })
					})
				}
				side(0).Style(s.Align(s.End))
				ui.Box().Style(s.Width(1), s.Background(s.Palette.Border))
				side(1)
			})
		})
	})
}
