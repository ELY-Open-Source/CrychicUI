package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var expanding = s.Of(s.Overflow(s.ClipY), ui.Animate(&ui.Transition{Animation: ui.Smooth, Size: true}))

// Expand animates its height to fit content as content changes.
func Expand(content func()) ui.Element {
	if content == nil {
		panic("motion: Expand needs content")
	}
	return ui.Column().Style(expanding).Children(content)
}
