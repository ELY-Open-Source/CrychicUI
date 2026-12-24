package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Bento is one tile; Wide spans two columns.
type Bento struct {
	ID, Icon, Title, Text string
	Wide                  bool
	Media                 *ui.Bitmap
}

// BentoFeaturesOptions word the section.
type BentoFeaturesOptions struct{ Title, Text string }

// BentoFeatures lays features out in tiles of two widths.
func BentoFeatures(tiles []Bento, o BentoFeaturesOptions) ui.Element {
	if len(tiles) == 0 {
		panic(fmt.Sprintf("marketing: BentoFeatures %q needs tiles", o.Title))
	}
	for _, b := range tiles {
		if b.Icon == "" {
			panic(fmt.Sprintf("marketing: BentoFeatures tile %q needs an icon", b.Title))
		}
	}
	distinct("BentoFeatures", o.Title, tiles, func(b Bento) string { return b.Title }, func(b Bento) string { return b.ID })
	return section(16).Children(func() {
		heading(always(o.Title), o.Text)
		ui.Box().BaseStyle(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, b := range tiles {
				ink := inks[i%len(inks)]
				rest, lit := mixed(s.Palette.Background, ink, 0.05), mixed(s.Palette.Background, ink, 0.1)
				cell := ui.Column().BaseStyle(s.Gap(8)).Style(s.MinWidth(0), s.Radius(kit.Radius(1.5)), clipped, edged, snappy,
					s.Dynamic(func() s.Attr { return s.Of(s.Background(rest()), s.Hover(s.Background(lit()))) }))
				if b.Wide {
					cell.Style(s.ColumnSpan(2))
				}
				arrive(cell).Children(func() {
					if b.Media != nil {
						ui.Box().Style(filled, s.AspectRatio(3), clipped).Children(func() {
							kit.Arrive(cover(always(b.Media)), kit.From{Scale: 1.06, Fade: 1}, 0)
						})
					}
					ui.Column().BaseStyle(s.Gap(6), s.Padding(16)).Style(filled).Children(func() {
						tile(b.Icon, ink, 9)
						say(b.Title, 0.92, bold, filled)
						mute(b.Text, 0.8, filled)
					})
				})
			}
		})
	})
}
