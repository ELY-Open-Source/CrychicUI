package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SocialLink is one external profile link.
type SocialLink struct {
	ID, Name, Icon, URL string
}

func linkID(l SocialLink) string { return l.ID }

// SocialLinks opens icon links; cue Tap.
func SocialLinks[V ui.ListValue[SocialLink]](links V, opened *ui.Signal[string]) ui.Element {
	const bad = "social: SocialLinks needs links and state"
	if opened == nil {
		panic(bad)
	}
	all := listed(links, linkID, bad, func(all []SocialLink) {
		for _, link := range all {
			if link.Name == "" || link.Icon == "" || link.URL == "" {
				panic(fmt.Sprintf("social: SocialLinks link %q needs a name, icon and URL", link.ID))
			}
		}
		unique("SocialLinks", column(all, linkID))
	})
	c, accent := ui.Current(), s.Palette.Accent
	root := ui.Box().BaseStyle(across, s.Gap(8), s.Wrap(true)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		each(all, func(_ string, at func() spot[SocialLink]) {
			name := func() string { return at().item.Name }
			on := func() bool { return opened.Get() == at().item.URL }
			glow := s.Of(s.Background(accent.Alpha(0.12)), s.BorderColor(accent.Alpha(0.6)), accented)
			b := ui.ButtonBase().BaseStyle(centered, s.Size(40)).Label(name).Role(ui.RoleLink).Tooltip(name).Checked(on)
			kit.Press(b.Style(kept, round, edge, muted, s.Background(s.Palette.Background), s.Hover(glow), s.When(on, glow)))
			arrive(b).Children(func() { glyph(func() string { return at().item.Icon }, 18) })
			kit.OnClick(b, sound.Tap, func() {
				now, was := ui.Untrack(at), opened.Peek()
				c.OpenURL(now.item.URL)
				opened.Set(now.item.URL)
				kit.Log("SocialLinks", "opened", "index", now.index)
				if was != now.item.URL {
					root.SetChanged()
				}
			})
		})
	})
}
