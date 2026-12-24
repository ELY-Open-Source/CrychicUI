package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toggle is a switch whose knob springs.
func Toggle(label string, on *ui.Signal[bool]) ui.Element {
	if on == nil || label == "" {
		panic("choice: " + who("Toggle", label) + " needs a label and state")
	}
	root := ui.SwitchBase(on).Label(label).BaseStyle(line, s.Gap(8)).Children(func() {
		track(on.Get)
		ui.Text(label)
	})
	return edited(root, sound.Toggle, func() { kit.Log("Toggle", "toggled", "on", on.Peek()) })
}
