package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Side is the edge content slides in from.
type Side int

// Sides; Start and End follow the text direction.
const (
	Bottom Side = iota
	Top
	Start
	End
)

// SlideInOptions tune a SlideIn.
type SlideInOptions struct {
	// From is the edge content comes from; Bottom when zero.
	From Side
}

// SlideIn slides content in from an edge on first build.
func SlideIn(o SlideInOptions, content func()) ui.Element {
	if content == nil {
		panic("motion: SlideIn needs content")
	}
	var x, y float32
	switch o.From {
	case Bottom:
		y = 1
	case Top:
		y = -1
	case Start:
		x = -1
	case End:
		x = 1
	default:
		panic("motion: SlideIn has an unknown side")
	}
	c, d, k := ui.Current(), kit.Space(6), ui.Keyframes(arrive)
	return ui.Box().Style(ui.LiveOpacity(k), ui.LivePose(func() s.Transform {
		away := d() * (1 - k.Get())
		if c.Direction() == ui.RightToLeft {
			return s.Transform{X: -x * away, Y: y * away}
		}
		return s.Transform{X: x * away, Y: y * away}
	})).Children(content)
}
