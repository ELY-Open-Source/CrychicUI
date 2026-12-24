package project

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocCardOptions word the edit line; Author and Preview are optional.
type DocCardOptions struct{ LastEdit, By, Author, Preview, Icon string }

// DocCard shows a document with icon and last edit.
func DocCard(title, lastEdit string, o DocCardOptions) ui.Element {
	if title == "" || lastEdit == "" {
		panic(fmt.Sprintf("project: DocCard %q needs a title and edit time", title))
	}
	def(&o.LastEdit, "Edited %s")
	def(&o.By, "Edited %s by %s")
	def(&o.Icon, "file-text")
	meta := fmt.Sprintf(o.LastEdit, lastEdit)
	if o.Author != "" {
		meta = fmt.Sprintf(o.By, lastEdit, o.Author)
	}
	return kit.Lift(card(s.Gap(10), s.Padding(12))).Group().Children(func() {
		ui.Box().BaseStyle(across, s.Gap(10)).Style(filled).Children(func() {
			tile(o.Icon, always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(3)).Style(flexible).Children(func() {
				ui.Text(title).Style(rem(0.88), bold, filled, s.MinWidth(0), s.SingleLine(true))
				ui.Box().BaseStyle(across, s.Gap(6)).Style(filled).Children(func() {
					if o.Author != "" {
						face(func() string { return o.Author }, 5, 0.5)
					}
					kit.Muted(meta).Style(rem(0.72), restLine)
				})
			})
			glyph("arrow-up-right", 16).Style(s.TextColor(s.Palette.Accent), eased, s.Opacity(0), s.X(4),
				s.GroupHover(s.Opacity(1), s.X(0)))
		})
		if o.Preview != "" {
			kit.Muted(o.Preview).BaseStyle(s.Padding(8, 10)).Style(rem(0.75), filled, s.Radius(kit.Radius(1)),
				s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		}
	})
}
