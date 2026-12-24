package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Badge is one earned profile badge; Detail is optional.
type Badge struct {
	ID, Name, Icon, Detail string
}

func badgeID(b Badge) string { return b.ID }

var badgeInks = [...]s.Color{s.Palette.Accent, s.Palette.Warning, s.Palette.Success, s.Palette.Danger}

// ProfileBadges shows badges earned by a profile.
func ProfileBadges[V ui.ListValue[Badge]](badges V) ui.Element {
	all := listed(badges, badgeID, "social: ProfileBadges needs badges", func(all []Badge) {
		for _, badge := range all {
			if badge.Name == "" || badge.Icon == "" {
				panic(fmt.Sprintf("social: ProfileBadges badge %q needs a name and icon", badge.ID))
			}
		}
		unique("ProfileBadges", column(all, badgeID))
	})
	return ui.Box().BaseStyle(s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(8)).Style(filled).Role(ui.RoleGroup).Children(func() {
		arrive := kit.Stagger()
		each(all, func(_ string, at func() spot[Badge]) {
			ink := func() s.Color { return badgeInks[at().index%len(badgeInks)] }
			tile := ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center), s.Padding(12, 8)).
				Style(edge, s.MinWidth(0), s.Radius(kit.Radius(1)), s.Background(s.Palette.Background))
			arrive(tile).Children(func() {
				medal := ui.Box().BaseStyle(centered, s.Size(44)).Style(kept, round, s.BorderWidth(1), s.TextColor(ink),
					s.Background(func() s.Color { return ink().Alpha(0.14) }), s.BorderColor(func() s.Color { return ink().Alpha(0.35) }))
				turn(medal, -20, 0.5, 1).Children(func() { glyph(func() string { return at().item.Icon }, 20) })
				ui.Text(func() string { return at().item.Name }).Style(size(0.78), bold, fullLine, middle)
				ui.Show(func() bool { return at().item.Detail != "" }, func() {
					kit.Muted(func() string { return at().item.Detail }).Style(size(0.68), fullLine, middle)
				})
			})
		})
	})
}
