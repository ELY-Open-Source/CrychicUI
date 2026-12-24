package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleRow is a setting row with title, description and switch.
func ToggleRow(title, description string, on *ui.Signal[bool]) ui.Element {
	if on == nil || title == "" {
		panic("choice: " + who("ToggleRow", title) + " needs a title and state")
	}
	root := ui.SwitchBase(on).Label(title).BaseStyle(line, s.Gap(12), s.Padding(8, 0)).Style(s.Width(s.Fill)).Children(func() {
		cardCopy(title, description)
		track(on.Get)
	})
	return edited(root, sound.Toggle, func() { kit.Log("ToggleRow", "toggled", "on", on.Peek()) })
}
