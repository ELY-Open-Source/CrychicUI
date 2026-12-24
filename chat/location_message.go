package chat

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	placeBase   = s.Width(280)
	placeLook   = s.Of(hugged, bordered, surface, s.Overflow(s.Clip))
	addressBase = s.Of(across, s.Gap(6), s.Padding(8, 12))
)

// LocationMessage is a map tile with pin and address.
func LocationMessage(address string) ui.Element {
	if address == "" {
		panic("chat: LocationMessage needs an address")
	}
	root := ui.Column().BaseStyle(placeBase).Style(placeLook, s.Radius(kit.Radius(2))).Role(ui.RoleGroup).Label(address)
	return root.Children(func() {
		ui.Box().BaseStyle(centered).Style(filled, s.AspectRatio(2)).Draw(kit.Inside(0, streets)).Children(func() {
			kit.Arrive(glyph("map-pin").Style(danger), kit.From{Y: -12, Fade: 1}, 0)
		})
		ui.Box().BaseStyle(addressBase).Style(filled).Children(func() {
			glyph("map-pin").Style(muted)
			ui.Text(address).Style(flexible, rem(0.9))
		})
	})
}

// streets draws a map's faint grid.
func streets(p *ui.Painter, r ui.Rect) {
	ink := s.Palette.Border.Alpha(0.6)
	p.Fill(r, s.Palette.SurfaceHover.Alpha(0.5), 0)
	for i := 1; i < 5; i++ {
		x := r.X + r.W*float32(i)/5
		p.Line(x, r.Y, x, r.Y+r.H, 1, ink)
	}
	for i := 1; i < 3; i++ {
		y := r.Y + r.H*float32(i)/3
		p.Line(r.X, y, r.X+r.W, y, 1, ink)
	}
}
