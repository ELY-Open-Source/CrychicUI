package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	overlayLook = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
	faintLook   = s.Of(s.Position(s.Absolute), s.Rotate(-20), s.TextColor(s.Palette.Text.Alpha(0.06)))
)

// Watermark tiles faint text over its content.
func Watermark(text string, content func()) ui.Element {
	need(content, named("Watermark", text), "content")
	across, down := kit.Space(18), kit.Space(12)
	return ui.Box().Children(func() {
		content()
		overlay := ui.Box().Style(overlayLook).PassThrough(true)
		size := overlay.Size()
		tiles := func() []ui.Point {
			var at []ui.Point
			for y := float32(0); y < size.Get().Height; y += down() {
				for x := float32(0); x < size.Get().Width; x += across() {
					at = append(at, ui.Point{X: x, Y: y})
				}
			}
			return at
		}
		kit.Arrive(overlay, kit.From{Fade: 1}, 0).Children(func() {
			ui.For(tiles, func(p ui.Point) ui.Point { return p }, func(p ui.Point) {
				ui.Text(text).Style(faintLook, s.Left(p.X), s.Top(p.Y)).PassThrough(true)
			})
		})
	})
}
