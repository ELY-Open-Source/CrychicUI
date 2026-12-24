package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Float offsets content over its parent; offset springs.
func Float[X, Y ui.FloatValue](x X, y Y, content func()) ui.Element {
	need("Float", "x", x)
	need("Float", "y", y)
	need("Float", "content", content)
	spring := func(read func() float32) func() float32 {
		return ui.AnimateTo(func() float32 {
			v := read()
			if !finite(v) {
				panic("layout: Float offset must be finite")
			}
			return v
		}, ui.Snappy).Get
	}
	return ui.Box().Style(s.Position(s.Absolute), s.Left(spring(number(x))), s.Top(spring(number(y)))).Children(content)
}
