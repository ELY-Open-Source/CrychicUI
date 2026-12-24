package choice

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Option is a radio whose dot scales in.
func Option(label, value string, selected *ui.Signal[string]) ui.Element {
	if selected == nil || label == "" {
		panic(fmt.Sprintf("choice: Option %q needs a label and selection", label))
	}
	root := ui.RadioBase(selected, value).Label(label).Group().BaseStyle(line, s.Gap(8)).Children(func() {
		dot(func() bool { return selected.Get() == value })
		ui.Text(label)
	})
	return edited(root, sound.Select, func() { kit.Log("Option", "selected") })
}
