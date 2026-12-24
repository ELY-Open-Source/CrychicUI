package project

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PriorityOptions are the priority labels.
type PriorityOptions struct{ Urgent, High, Medium, Low string }

// Priority selects urgent to low; cue Select.
func Priority(level *ui.Signal[PriorityLevel], o PriorityOptions) ui.Element {
	const bad = "project: Priority needs a level"
	if level == nil {
		panic(bad)
	}
	now := ui.NewMemo(func() PriorityLevel {
		v := level.Get()
		if v > Low {
			panic(bad)
		}
		return v
	})
	def(&o.Urgent, "Urgent")
	def(&o.High, "High")
	def(&o.Medium, "Medium")
	def(&o.Low, "Low")
	root := ui.Box().BaseStyle(across, s.Wrap(true), s.Gap(6)).Role(ui.RoleGroup)
	return root.Children(func() {
		arrive := kit.Stagger()
		for _, value := range []PriorityLevel{Urgent, High, Medium, Low} {
			name := priorityText(value, o.Urgent, o.High, o.Medium, o.Low)
			mark, ink := priorityLook(value)
			on := func() bool { return now.Get() == value }
			arrive(pill(func() string { return name }, on, always(ink), func() {
				if level.Peek() == value {
					return
				}
				level.Set(value)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Priority", "selected", "level", value)
			}, func() {
				glyph(mark, 14).Style(s.TextColor(ink))
				ui.Text(name).Style(rem(0.75), bold, kept)
			}))
		}
	})
}
