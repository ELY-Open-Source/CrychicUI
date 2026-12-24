package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// MarqueeOptions tune a Marquee.
type MarqueeOptions struct {
	// Speed is DIPs per second; 10 spaces when zero.
	Speed float32
}

// Marquee loops a row of content; hover pauses it.
func Marquee(o MarqueeOptions, content func()) ui.Element {
	if content == nil {
		panic("motion: Marquee needs content")
	}
	return belt(false, positive("Marquee", "Speed", o.Speed, kit.Space(10)), content)
}
