package social

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommunityData is one community; Icon, Cover, Faces are optional.
type CommunityData struct {
	ID, Name, Description, Icon string
	Members                     int
	Cover                       ui.ImageSource
	Faces                       []string
}

// CommunityOptions word the join pill; Members formats the grouped count.
type CommunityOptions struct{ Join, Joined, Members string }

// Community joins a community card; cue Toggle.
func Community(community func() CommunityData, joined *ui.Signal[bool], o CommunityOptions) ui.Element {
	now := datum(community, func(d CommunityData) {
		if d.ID == "" || d.Name == "" || d.Description == "" || d.Members < 0 || joined == nil {
			panic(fmt.Sprintf("social: Community %q needs id, description, members and state", d.Name))
		}
	})
	def(&o.Join, "Join")
	def(&o.Joined, "Joined")
	def(&o.Members, "%s members")
	number := numbers()
	root := card()
	return root.Children(func() {
		ui.Box().BaseStyle(s.Height(64)).Style(filled, clipped, s.Background(s.Palette.Accent.Alpha(0.18))).Children(func() {
			ui.Show(func() bool { return now.Get().Cover != nil }, func() { cover(func() ui.ImageSource { return now.Get().Cover }) })
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(0, 14, 14, 14)).Style(filled).Children(func() {
			tile := ui.Box().BaseStyle(s.Size(48), s.Margin(-24, 0, 0, 0)).Style(s.Radius(kit.Radius(1.5)), s.Background(s.Palette.Background),
				s.BorderWidth(kit.Space(0.75)), s.BorderColor(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.Palette.Text.Alpha(0.12)}))
			kit.Arrive(tile, kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() {
				ui.Box().BaseStyle(centered).Style(s.Size(s.Fill), s.Radius(kit.Radius(1)), s.Background(s.Palette.Accent.Alpha(0.14)), accented).
					Children(func() {
						glyph(func() string {
							mark := now.Get().Icon
							def(&mark, "users")
							return mark
						}, 22)
					})
			})
			ui.Text(func() string { return now.Get().Name }).Style(size(1.05), bold, filled)
			kit.Muted(func() string { return now.Get().Description }).Style(size(0.82), filled)
			ui.Box().BaseStyle(across, s.Gap(8), s.Padding(4, 0, 0, 0)).Style(filled).Children(func() {
				ui.Show(func() bool { return len(now.Get().Faces) > 0 }, func() {
					display.AvatarGroup(func() []display.AvatarGroupItem { return faces(now.Get().Faces) }, display.AvatarGroupOptions{})
				})
				kit.Numeric(func() string { return fmt.Sprintf(o.Members, number(now.Get().Members)) }).Style(size(0.78), muted, restLine)
				text := pick(joined.Get, o.Joined, o.Join)
				kit.OnClick(follow(text, text, "plus", joined.Get), sound.Toggle, func() {
					joined.Set(!joined.Peek())
					kit.Log("Community", "joined", "on", joined.Peek())
					root.SetChanged()
				})
			})
		})
	})
}
