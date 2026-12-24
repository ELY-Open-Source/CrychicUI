package desktop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AboutOptions describe the app; Format words the version.
type AboutOptions struct{ Icon, Version, Format, Copyright, Credits string }

var aboutBase = s.Of(s.Gap(8), centered, s.Padding(24, 20))

// About is an app's about window.
func About(app string, o AboutOptions) ui.Element {
	def(&o.Icon, "app-window")
	def(&o.Format, "Version %s")
	if blank(app) {
		panic("desktop: About needs an app name")
	}
	return window().Role(ui.RoleGroup).Label(app).Children(func() {
		titleBar(always(""), always(true))
		ui.Column().BaseStyle(aboutBase).Style(filled).Children(func() {
			mark := tile(o.Icon, s.Palette.Accent, 18).Style(rounded(3), s.MarginBottom(kit.Space(2)))
			kit.Arrive(mark, kit.From{Scale: 0.6, Fade: 1}, 0)
			ui.Text(app).Style(rem(1.2), bold, filled, center)
			if o.Version != "" {
				ui.Text(fmt.Sprintf(o.Format, o.Version)).Style(mono, rem(0.76), muted, fullLine, center)
			}
			if o.Credits != "" {
				kit.Muted(o.Credits).BaseStyle(s.MaxWidth(320), s.Margin(8, 0, 0, 0)).Style(rem(0.78), filled, center)
			}
			if o.Copyright != "" {
				ui.Text(o.Copyright).Style(rem(0.68), s.TextColor(s.Palette.TextMuted.Alpha(0.8)), filled, center)
			}
		})
	})
}
