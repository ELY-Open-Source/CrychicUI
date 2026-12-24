package mail

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Notice is one notification row; Detail and Icon are optional.
type Notice struct {
	ID, Text, Detail, Time, Icon string
}

var (
	noticeLook = s.Of(filled, s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)))
	fresh = s.Of(s.Background(s.Palette.Accent.Alpha(0.05)), s.Hover(s.Background(s.Palette.Accent.Alpha(0.05))))
)

// Notification opens a notification row; cue Tap.
func Notification(notice Notice, opened *ui.Signal[bool]) ui.Element {
	if notice.ID == "" || notice.Text == "" || notice.Time == "" || opened == nil {
		panic(fmt.Sprintf("mail: Notification %q needs text, time, and state", notice.ID))
	}
	def(&notice.Icon, "bell")
	unread := func() bool { return !opened.Get() }
	root := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(10, 12)).
		Style(noticeLook, s.Radius(kit.Radius(1)), s.When(unread, fresh)).Label(notice.Text))
	root.OnClick(func() {
		if !opened.Peek() {
			opened.Set(true)
			root.SetChanged()
		}
		sound.Play(sound.Tap)
		kit.Log("Notification", "opened")
	})
	kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
	return root.Children(func() {
		ui.Box().BaseStyle(across, s.Align(s.Start), s.Gap(10)).Style(filled).Children(func() {
			tile(notice.Icon, always(s.Palette.Accent))
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				text(notice.Text, 0.85, filled, s.When(unread, bold))
				if notice.Detail != "" {
					quiet(notice.Detail, 0.75, filled)
				}
				quiet(notice.Time, 0.7)
			})
			ui.Box().BaseStyle(s.Padding(4, 0, 0, 0)).Style(kept).Children(func() {
				ui.Box().BaseStyle(s.Size(8)).Style(pill, eased,
					s.Background(func() s.Color { return s.Palette.Accent.Alpha(unit(unread())) }))
			})
		})
	})
}
