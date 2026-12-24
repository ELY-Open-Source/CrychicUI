package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SectionSwitch is segments over sections; the section slides.
func SectionSwitch(label string, names []string, active *ui.Signal[string], section func(name string)) ui.Element {
	if section == nil {
		panic(fmt.Sprintf("navigation: SectionSwitch %q needs sections", label))
	}
	root := ui.Column().BaseStyle(upward, s.Gap(12))
	return root.Children(func() {
		choice.Segments(label, names, active).OnChange(func() {
			root.SetChanged()
			kit.Log("SectionSwitch", "switched", "index", slices.Index(names, active.Peek()))
		})
		kit.Slide(func() int { return slices.Index(names, active.Get()) }, func(i int) { section(names[i]) })
	})
}
