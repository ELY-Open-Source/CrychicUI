package layout

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AspectBox holds width over height at ratio; it resizes smoothly.
func AspectBox[V ui.FloatValue](ratio V, content func()) ui.Element {
	need("AspectBox", "ratio", ratio)
	need("AspectBox", "content", content)
	read := number(ratio)
	return ui.Box().Style(sized, s.Width(s.Fill), s.Overflow(s.Clip), s.AspectRatio(func() float32 {
		r := read()
		if !finite(r) || r <= 0 {
			panic("layout: AspectBox ratio must be finite and positive")
		}
		return r
	})).Children(content)
}
