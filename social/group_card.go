package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GroupData is one social group; Icon and Faces are optional.
type GroupData struct {
	ID, Name, Privacy, Icon string
	Private                 bool
	Members                 int
	Faces                   []string
}

// GroupCardOptions format the grouped member count.
type GroupCardOptions struct{ Members string }

// GroupCard shows group members and privacy.
func GroupCard(group func() GroupData, o GroupCardOptions) ui.Element {
	now := datum(group, func(d GroupData) {
		if d.ID == "" || d.Name == "" || d.Privacy == "" || d.Members < 0 {
			panic(fmt.Sprintf("social: GroupCard %q needs id, privacy and members", d.Name))
		}
	})
	def(&o.Members, "%s members")
	number := numbers()
	private := func() bool { return now.Get().Private }
	ink := func() s.Color {
		if private() {
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	return card(across, s.Gap(12), s.Padding(12)).Style(lit, recolor).Children(func() {
		ui.Box().BaseStyle(centered, s.Size(48)).Style(kept, s.Radius(kit.Radius(1.5)), s.Background(s.Palette.Accent.Alpha(0.14)), accented).
			Children(func() {
				glyph(func() string {
					mark := now.Get().Icon
					def(&mark, "users-round")
					return mark
				}, 22)
			})
		ui.Column().BaseStyle(s.Gap(4)).Style(flexible).Children(func() {
			ui.Text(func() string { return now.Get().Name }).Style(size(0.92), bold, fullLine)
			ui.Box().BaseStyle(across, s.Gap(8), s.Wrap(true)).Style(filled).Children(func() {
				ui.Box().BaseStyle(across, s.Gap(4), s.Padding(1, 8)).
					Style(round, s.Background(func() s.Color { return ink().Alpha(0.12) }), s.TextColor(ink)).Children(func() {
					glyph(pick(private, "lock", "globe"), 12)
					ui.Text(func() string { return now.Get().Privacy }).Style(size(0.7), bold, kept)
				})
				ui.Box().BaseStyle(across, s.Gap(4)).Style(muted).Children(func() {
					glyph("users", 12)
					kit.Numeric(func() string { return fmt.Sprintf(o.Members, number(now.Get().Members)) }).Style(size(0.75), kept)
				})
			})
		})
		ui.Show(func() bool { return len(now.Get().Faces) > 0 }, func() {
			display.AvatarGroup(func() []display.AvatarGroupItem { return faces(now.Get().Faces) }, display.AvatarGroupOptions{}).
				Style(s.AlignSelf(s.Center))
		})
	})
}
