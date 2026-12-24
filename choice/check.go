package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Check is a check box whose mark draws in.
func Check(label string, checked *ui.Signal[bool]) ui.Element {
	if checked == nil || label == "" {
		panic("choice: " + who("Check", label) + " needs a label and state")
	}
	root := checkRow(ui.CheckboxBase(checked), label, checked.Get, nil)
	return edited(root, sound.Toggle, func() { kit.Log("Check", "toggled", "on", checked.Peek()) })
}

// checkRow lays out a check box and its label.
func checkRow(root ui.Element, label string, on, mixed func() bool, look ...s.Attr) ui.Element {
	return root.Label(label).Group().BaseStyle(line, s.Gap(8)).Children(func() {
		box(on, mixed)
		ui.Text(label).Style(look...)
	})
}
