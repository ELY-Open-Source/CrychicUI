package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var spaceBase = s.Of(line, s.Gap(8), s.Padding(6, 8))

// WorkspaceSwitcher picks a workspace from a list with avatars.
func WorkspaceSwitcher(label string, spaces []string, picked *ui.Signal[string], open *ui.Signal[bool]) ui.Element {
	bad := fmt.Sprintf("navigation: WorkspaceSwitcher %q needs workspaces, a pick and open", label)
	if label == "" || len(spaces) == 0 || picked == nil || open == nil {
		panic(bad)
	}
	kit.Unique(spaces, same, who("WorkspaceSwitcher", label))
	oneOf(bad, spaces, picked)
	m, size := dropdown("WorkspaceSwitcher", open), kit.Space(6)
	opening(m.Trigger.BaseStyle(spaceBase), label, open.Get).Children(func() {
		display.Avatar(picked, nil).Style(s.Width(size), s.Height(size))
		ui.Text(picked).Style(bold, single).ContentTransition(ui.ContentTransition{})
		glyph("chevrons-up-down").Style(muted)
	})
	popup(m, 56, func() {
		for i, name := range spaces {
			checked(m, name, func() bool { return picked.Get() == name }, sound.Select, func() {
				display.Avatar(name, nil).Style(s.Width(size), s.Height(size))
			}, func() {
				picked.Set(name)
				kit.Log("WorkspaceSwitcher", "picked", "index", i)
			})
		}
	})
	return m.Trigger
}
