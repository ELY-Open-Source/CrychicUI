package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DockSide is the parent edge a Dock clings to.
type DockSide int

// Dock sides.
const (
	DockLeft DockSide = iota
	DockRight
	DockTop
	DockBottom
)

var dockLook = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true, Size: true}), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.1)}))

// Dock slides an open panel from its parent's side.
func Dock[V ui.BoolValue](side func() DockSide, open V, content func()) ui.Element {
	need("Dock", "side", side)
	need("Dock", "open", open)
	need("Dock", "content", content)
	wide, high := s.Width(kit.Rem(16)), s.Height(kit.Rem(12))
	edges := [...]s.Attr{
		DockLeft:   s.Of(s.Top(0), s.Bottom(0), s.Left(0), wide),
		DockRight:  s.Of(s.Top(0), s.Bottom(0), s.Right(0), wide),
		DockTop:    s.Of(s.Top(0), s.Left(0), s.Right(0), high),
		DockBottom: s.Of(s.Bottom(0), s.Left(0), s.Right(0), high),
	}
	slide := func(x, y float32) s.Attr {
		away := s.TranslatePercent(x, y)
		return s.Of(s.Enter(away), s.Exit(away))
	}
	slides := [...]s.Attr{
		DockLeft:   slide(-100, 0),
		DockRight:  slide(100, 0),
		DockTop:    slide(0, -100),
		DockBottom: slide(0, 100),
	}
	at := func(looks [4]s.Attr) s.Attr {
		return s.Dynamic(func() s.Attr {
			v := side()
			if v < DockLeft || v > DockBottom {
				panic("layout: Dock side out of range")
			}
			return looks[v]
		})
	}
	return ui.Box().PassThrough(true).Style(s.Position(s.Absolute), at(edges)).Children(func() {
		ui.Show(open, func() {
			ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled, dockLook, at(slides)).Children(content)
		})
	})
}
