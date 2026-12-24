package project

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusOptions are the status labels.
type StatusOptions struct{ Todo, Doing, Done string }

// Status selects status with colored dots; cue Select.
func Status(status *ui.Signal[TaskStatus], o StatusOptions) ui.Element {
	const bad = "project: Status needs a state"
	if status == nil {
		panic(bad)
	}
	now := ui.NewMemo(func() TaskStatus {
		v := status.Get()
		if v > Done {
			panic(bad)
		}
		return v
	})
	def(&o.Todo, "To do")
	def(&o.Doing, "Doing")
	def(&o.Done, "Done")
	root := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		for _, value := range []TaskStatus{Todo, Doing, Done} {
			name := statusText(value, o.Todo, o.Doing, o.Done)
			mark, ink := statusLook(value)
			on := func() bool { return now.Get() == value }
			arrive(pill(func() string { return name }, on, always(ink), func() {
				if status.Peek() == value {
					return
				}
				status.Set(value)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Status", "selected", "status", value)
			}, func() {
				ui.DynamicOn(on, func(bool) {
					kit.Arrive(glyph(mark, 14).Style(s.TextColor(ink)), kit.From{Scale: 0.6, Fade: 1}, 0)
				})
				ui.Text(name).Style(rem(0.75), bold, kept)
			}))
		}
	})
}
