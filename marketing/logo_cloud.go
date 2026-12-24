package marketing

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Logo is a customer mark: an icon and a wordmark.
type Logo struct{ ID, Name, Icon string }

// LogoCloudOptions word the row.
type LogoCloudOptions struct{ Title string }

// LogoCloud scrolls customer logos in a loop; hover pauses it.
func LogoCloud(logos []Logo, o LogoCloudOptions) ui.Element {
	def(&o.Title, "Trusted by teams at")
	if len(logos) < 2 {
		panic(fmt.Sprintf("marketing: LogoCloud %q needs two logos or more", o.Title))
	}
	for _, l := range logos {
		if l.Icon == "" {
			panic(fmt.Sprintf("marketing: LogoCloud logo %q needs an icon", l.Name))
		}
	}
	distinct("LogoCloud", o.Title, logos, func(l Logo) string { return l.Name }, func(l Logo) string { return l.ID })
	root := ui.Column().BaseStyle(s.Gap(12), s.Align(s.Center), s.Padding(16, 0)).Style(filled).Role(ui.RoleGroup).Label(o.Title)
	return root.Children(func() {
		mute(o.Title, 0.76, bold, midText)
		motion.Marquee(motion.MarqueeOptions{}, func() {
			ui.Box().BaseStyle(across, s.Gap(32), s.Padding(0, 16)).Style(muted).Children(func() {
				for _, l := range logos {
					ui.Box().BaseStyle(across, s.Gap(6)).Style(kept).Children(func() {
						glyph(l.Icon, 20)
						say(l.Name, 1, bold, kept)
					})
				}
			})
		}).Style(filled)
	})
}
