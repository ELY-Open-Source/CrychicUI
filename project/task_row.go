package project

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var checkLook = s.Of(kept, s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Success.Alpha(0)),
	s.TextColor(s.Palette.AccentText), s.Hover(s.BorderColor(s.Palette.TextMuted)),
	s.Checked(s.BorderColor(s.Palette.Success), s.Background(s.Palette.Success)))

// TaskRow checks a task; the title strikes; cue Toggle.
func TaskRow(task func() Task, done *ui.Signal[bool]) ui.Element {
	now := checkedTask("TaskRow", task)
	if done == nil {
		panic("project: TaskRow needs done")
	}
	title, assignee := func() string { return now().Title }, func() string { return now().Assignee }
	root := ui.Box().BaseStyle(across, s.Gap(12), s.Padding(8, 12)).Style(filled, s.Radius(kit.Radius(1)), eased,
		s.Background(s.Palette.SurfaceHover.Alpha(0)), s.Hover(s.Background(s.Palette.SurfaceHover.Alpha(0.6)))).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		kit.Press(ui.ButtonBase().BaseStyle(centered, s.Size(20)).Style(checkLook)).Label(title).Checked(done).OnClick(func() {
			done.Set(!done.Peek())
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("TaskRow", "toggled", "done", done.Peek())
		}).Children(func() {
			ui.Show(done, func() { kit.Arrive(glyph("check", 12), kit.From{Scale: 0.4, Fade: 1}, 0) })
		})
		ui.Text(title).Style(rem(0.85), restLine, eased, s.TextColor(s.Palette.Text), s.When(done, struck))
		due(func() string { return now().Due })
		ui.Show(func() bool { return assignee() != "" }, func() { face(assignee, 6, 0.6).Tooltip(assignee) })
	})
}
