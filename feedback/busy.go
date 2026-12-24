package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Busy is a spinner and text fading to done.
func Busy[V ui.BoolValue](busy V, working, done string) ui.Element {
	if working == "" || done == "" {
		panic("feedback: Busy needs working and done text")
	}
	needed("Busy", working, "busy", busy)
	on := flag(busy)
	text := func() string {
		if on() {
			return working
		}
		return done
	}
	root := ui.Box().BaseStyle(across, s.Gap(8)).Style(atStart).Role(ui.RoleStatus).Label(text)
	return root.Children(func() {
		ui.Box().BaseStyle(centered, s.Size(16, 16)).Children(func() {
			ui.Show(on, func() {
				Spin(working, SpinOptions{Size: SpinSmall}).Style(fade)
			}, func() {
				glyph("check").Style(s.TextColor(s.Palette.Success), fade)
			})
		})
		kit.Muted(text).ContentTransition(ui.ContentTransition{})
	})
}
