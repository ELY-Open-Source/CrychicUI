package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerticalMarqueeOptions tune a VerticalMarquee.
type VerticalMarqueeOptions struct {
	// Height is the window shown; 40 spaces when zero.
	Height float32
	// Speed is DIPs per second; 6 spaces when zero.
	Speed float32
}

// VerticalMarquee loops a column of content; hover pauses it.
func VerticalMarquee(o VerticalMarqueeOptions, content func()) ui.Element {
	if content == nil {
		panic("motion: VerticalMarquee needs content")
	}
	h := positive("VerticalMarquee", "Height", o.Height, kit.Space(40))
	return belt(true, positive("VerticalMarquee", "Speed", o.Speed, kit.Space(6)), content).Style(s.Height(h))
}
