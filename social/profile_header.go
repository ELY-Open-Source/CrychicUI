package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileHeaderOptions are the follow labels.
type ProfileHeaderOptions struct{ Follow, Following string }

// ProfileHeader shows a profile and follows; cue Toggle.
func ProfileHeader(user User, following *ui.Signal[bool], o ProfileHeaderOptions) ui.Element {
	validUser("ProfileHeader", user)
	if following == nil {
		panic("social: ProfileHeader " + user.Name + " needs state")
	}
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	root := card()
	return root.Children(func() {
		band := ui.Box().BaseStyle(s.Height(96)).Style(filled, clipped)
		if user.Cover != nil {
			band.Children(func() { cover(always(user.Cover)) })
		} else {
			band.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
					{Color: s.Palette.Accent.Alpha(0.35), At: 0}, {Color: s.Palette.Success.Alpha(0.25), At: 1}}}, 0)
			})
		}
		ui.Column().BaseStyle(s.Gap(6), s.Padding(0, 16, 16, 16)).Style(filled).Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End)).Style(filled).Children(func() {
				ui.Box().BaseStyle(s.Margin(-36, 0, 0, 0), s.Padding(4)).Style(kept, round, s.Background(s.Palette.Background)).
					Children(func() { avatar(always(user), 18) })
				ui.Box().Style(s.Grow(1))
				text := pick(following.Get, o.Following, o.Follow)
				kit.OnClick(follow(text, text, "user-plus", following.Get), sound.Toggle, func() {
					following.Set(!following.Peek())
					kit.Log("ProfileHeader", "following", "on", following.Peek())
					root.SetChanged()
				})
			})
			ui.Column().BaseStyle(s.Gap(1)).Style(filled).Children(func() {
				ui.Text(user.Name).Style(size(1.15), bold, filled)
				kit.Muted(user.Handle).Style(size(0.8))
			})
			if user.Bio != "" {
				ui.Text(user.Bio).Style(size(0.88), filled)
			}
		})
	})
}
