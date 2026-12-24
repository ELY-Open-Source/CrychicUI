package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	risen     = s.Of(s.Y(0), s.Opacity(1))
	riserLook = s.Of(cell, snappy, s.AlignSelf(s.End), s.JustifySelf(s.End), s.Y(12), s.Opacity(0), s.GroupHover(risen), s.GroupFocusWithin(risen))
)

// AlbumCardOptions tune an AlbumCard.
type AlbumCardOptions struct {
	Play string
	// Width of the card; zero gives the default.
	Width float32
}

// AlbumCard is a cover whose play button rises.
func AlbumCard(title, artist string, art *ui.Bitmap, playing *ui.Signal[bool], o AlbumCardOptions) ui.Element {
	if title == "" || playing == nil {
		panic(fmt.Sprintf("media: AlbumCard %q needs a title and state", title))
	}
	def(&o.Play, "Play")
	width := size("AlbumCard", title, o.Width, 44)
	root := kit.Lift(group(ui.Column(), title).BaseStyle(s.Gap(8)).Style(s.Width(width))).Group()
	return root.Children(func() {
		ui.Box().Style(layers, wide, s.AspectRatio(1), s.Radius(kit.Radius(1)), clip, sunk).Children(func() {
			cover(art, width).Style(cell)
			ui.Box().BaseStyle(s.Padding(8)).Style(riserLook, s.When(playing, risen)).Children(func() {
				button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).OnChange(func() {
					root.SetChanged()
					kit.Log("AlbumCard", "toggled", "playing", playing.Peek())
				})
			})
		})
		ui.Text(title).Style(single, bold)
		kit.Muted(artist).Style(single, s.FontSize(kit.Rem(0.8)))
	})
}
