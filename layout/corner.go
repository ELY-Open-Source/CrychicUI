package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CornerSpot is the parent corner a Corner sits in.
type CornerSpot int

// Corner spots.
const (
	CornerTopLeft CornerSpot = iota
	CornerTopRight
	CornerBottomLeft
	CornerBottomRight
)

// Corner places content at a parent's corner; content pops in.
func Corner(spot CornerSpot, content func()) ui.Element {
	need("Corner", "content", content)
	in := kit.Space(2)
	b := ui.Box().Style(s.Position(s.Absolute))
	switch spot {
	case CornerTopLeft:
		b.Style(s.Top(in), s.Left(in))
	case CornerTopRight:
		b.Style(s.Top(in), s.Right(in))
	case CornerBottomLeft:
		b.Style(s.Bottom(in), s.Left(in))
	case CornerBottomRight:
		b.Style(s.Bottom(in), s.Right(in))
	default:
		panic("layout: Corner spot out of range")
	}
	return kit.Arrive(b, kit.From{Scale: 0.9, Fade: 1}, 0).Children(content)
}
