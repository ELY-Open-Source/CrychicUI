package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var tileLook = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// Tiles lays square tiles in a wrapping grid; tiles lift.
func Tiles[T any, K comparable, V ui.ListValue[T]](size float32, items V, key func(T) K, item func(T)) ui.Element {
	need("Tiles", "items", items)
	need("Tiles", "item", item)
	if !finite(size) || size <= 0 {
		panic("layout: Tiles size must be finite and positive")
	}
	return ui.Box().BaseStyle(rowed, s.Wrap(true), s.Gap(12)).Style(s.Width(s.Fill)).Children(func() {
		each("Tiles", items, key, func(it T) {
			kit.Lift(ui.Column().Style(tileLook, s.Size(size, s.Length(size)), s.Radius(kit.Radius(1)))).Children(func() { item(it) })
		})
	})
}
