package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	mediaBody = s.Of(s.Gap(4), s.Padding(12))
	zooming   = s.Of(s.Width(s.Fill), s.GroupHover(s.Scale(1.05)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}))
)

// MediaCard is a card whose top image zooms on hover.
func MediaCard(title, body string, image *ui.Bitmap) ui.Element {
	if image == nil {
		panic("display: MediaCard needs an image")
	}
	return kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Group().Children(func() {
		ui.Image(image).Fit(ui.Cover).Style(zooming, s.Height(kit.Rem(8)))
		ui.Column().BaseStyle(mediaBody).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold))
			kit.Muted(body)
		})
	})
}
