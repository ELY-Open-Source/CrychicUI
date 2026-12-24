package social

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UserCard reveals a user hover card; cue Toggle.
func UserCard(user User, open *ui.Signal[bool]) ui.Element {
	validUser("UserCard", user)
	if open == nil {
		panic("social: UserCard " + user.Name + " needs state")
	}
	hovered, accent := ui.NewSignal(false), s.Palette.Accent
	root := ui.Column().BaseStyle(s.Gap(8), s.Align(s.Start)).Role(ui.RoleGroup)
	root.OnHover(func(in bool) { hovered.Set(in) })
	return root.Children(func() {
		glow := s.Background(accent.Alpha(0.1))
		b := ui.ButtonBase().BaseStyle(buttonRow, s.Gap(6), s.Padding(2, 8, 2, 2)).Label(user.Name).Checked(open)
		kit.Press(b.Style(round, s.Background(s.Palette.Background), s.Hover(glow), s.When(open, glow))).Children(func() {
			avatar(always(user), 6)
			ui.Text(user.Name).Style(size(0.85), bold, accented, kept)
		})
		kit.OnClick(b, sound.Toggle, func() {
			open.Set(!open.Peek())
			kit.Log("UserCard", "open", "on", open.Peek())
			root.SetChanged()
		})
		ui.Column().Children(func() {
			ui.Show(func() bool { return open.Get() || hovered.Get() }, func() {
				ui.Column().BaseStyle(s.Width(288)).Style(edge, clipped, s.Radius(kit.Radius(1)), s.Background(s.Palette.Background), floating, kit.Enter).
					Children(func() { userDetails(user) })
			})
		})
	})
}

func userDetails(user User) {
	band := ui.Box().BaseStyle(s.Height(56)).Style(filled, clipped)
	if user.Cover != nil {
		band.Children(func() { cover(always(user.Cover)) })
	} else {
		band.Style(s.Background(s.Palette.Accent.Alpha(0.2)))
	}
	ui.Column().BaseStyle(s.Gap(4), s.Padding(0, 12, 12, 12)).Style(filled).Children(func() {
		ui.Box().BaseStyle(s.Margin(-24, 0, 0, 0), s.Padding(3)).Style(round, s.AlignSelf(s.Start), s.Background(s.Palette.Background)).
			Children(func() { avatar(always(user), 12) })
		ui.Text(user.Name).Style(size(0.95), bold, filled)
		kit.Muted(user.Handle).Style(size(0.78))
		if user.Bio != "" {
			ui.Text(user.Bio).Style(size(0.82), filled)
		}
	})
}
