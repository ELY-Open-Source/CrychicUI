package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var noticeBase = s.Of(s.Align(s.Center), s.MaxWidth(400), s.Gap(8), s.Padding(24, 32))

// Notice is a centered message that scales in.
func Notice(glyph, title, body string) ui.Element {
	if title == "" {
		panic("feedback: Notice needs a title")
	}
	svg := icon.Must(glyph)
	root := ui.Column().BaseStyle(noticeBase).Style(s.AlignSelf(s.Center), s.Radius(rounder()), s.Background(s.Palette.Surface)).
		Role(ui.RoleStatus).Label(title)
	return kit.Arrive(root, kit.From{Scale: 0.94, Fade: 1}, 0).Children(func() {
		ui.Icon(svg).Style(s.Size(16, 16), s.TextColor(s.Palette.TextMuted))
		ui.Text(title).Style(bold, s.TextAlign(s.Center))
		if body != "" {
			kit.Muted(body).Style(s.TextAlign(s.Center))
		}
	})
}
