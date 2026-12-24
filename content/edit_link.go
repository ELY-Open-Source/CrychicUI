package content

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditLinkOptions word the link; Date is a layout.
type EditLinkOptions struct {
	Label, Updated, Date string
	// OnOpen runs as the user opens the source.
	OnOpen func()
}

var (
	editRow  = s.Of(across, wraps, s.Gap(12), s.Justify(s.SpaceBetween))
	editBase = s.Of(across, s.Gap(6), s.Padding(4, 6))
	editLook = s.Of(s.MinWidth(0), accented, s.Background(s.Palette.Accent.Alpha(0)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.08))))
)

// EditLink opens the page source; cue Tap.
func EditLink(url string, updated time.Time, o EditLinkOptions) ui.Element {
	def(&o.Label, "Edit this page")
	def(&o.Updated, "Updated %s")
	def(&o.Date, "Jan 2, 2006")
	if blank(url) {
		panic(fmt.Sprintf("content: EditLink %q needs a url", o.Label))
	}
	c := ui.Current()
	root := ui.Box().BaseStyle(editRow).Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, noted, 0).Children(func() {
		edit := kit.Press(ui.ButtonBase().BaseStyle(editBase).Style(editLook, rounded(1)).Label(o.Label).Role(ui.RoleLink).Group())
		kit.OnClick(edit, sound.Tap, func() {
			c.OpenURL(url)
			kit.Log("EditLink", "opened")
			if o.OnOpen != nil {
				o.OnOpen()
			}
		}).Children(func() {
			glyph("pencil", 14).Style(snappy, s.GroupHover(s.Rotate(-12)))
			say(o.Label, 0.82, bold, line, s.MinWidth(0)).BaseStyle(s.MaxWidth(280))
			glyph("external-link", 12).Style(s.TextColor(s.Palette.Accent.Alpha(0.7)))
		})
		if !updated.IsZero() {
			ui.Box().BaseStyle(across, s.Gap(6)).Style(s.MinWidth(0)).Children(func() {
				glyph("clock", 12).Style(muted)
				mute(fmt.Sprintf(o.Updated, updated.Format(o.Date)), 0.74, line, s.MinWidth(0)).BaseStyle(s.MaxWidth(280))
			})
		}
	})
}
