package content

import (
	"fmt"
	"net/url"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkCardOptions dress the card; Host defaults to the URL's.
type LinkCardOptions struct {
	Icon, Host string
	// OnOpen runs as the user opens the link.
	OnOpen func()
}

// LinkCard is a titled link with a description; cue Tap.
func LinkCard(title, text, link string, o LinkCardOptions) ui.Element {
	def(&o.Icon, "link")
	u, err := url.Parse(link)
	if blank(title) || err != nil || u.Scheme == "" {
		panic(fmt.Sprintf("content: LinkCard %q needs a title and an absolute url: %v", title, err))
	}
	def(&o.Host, u.Host)
	c, lit := ui.Current(), mixed(s.Palette.Background, s.Palette.SurfaceHover, 0.5)
	b := kit.Press(ui.ButtonBase().BaseStyle(topped, s.Gap(12), s.Padding(16)).Label(title).Role(ui.RoleLink).Group().
		Style(surfaceLook, rounded(1.5), s.Dynamic(func() s.Attr { return s.Hover(s.Background(lit()), s.BorderColor(s.Palette.Accent)) })))
	return kit.OnClick(kit.Arrive(b, rising, 0), sound.Tap, func() {
		c.OpenURL(link)
		kit.Log("LinkCard", "opened")
		if o.OnOpen != nil {
			o.OnOpen()
		}
	}).Children(func() {
		tile(o.Icon, s.Palette.Accent, 9)
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			say(title, 0.9, bold, filled)
			if text != "" {
				mute(text, 0.8, filled, s.LineHeight(1.5))
			}
			say(o.Host, 0.7, mono, accented, fullLine)
		})
		glyph("arrow-up-right", 16).Style(s.AlignSelf(s.Start), muted, snappy, s.GroupHover(accented, s.X(3), s.Y(-3)))
	})
}
