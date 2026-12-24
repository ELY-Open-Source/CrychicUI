package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AppFrame stacks top bar, content, status bar; bars slide.
func AppFrame(top, content, status func()) ui.Element {
	need("AppFrame", "top", top)
	need("AppFrame", "content", content)
	need("AppFrame", "status", status)
	return ui.Column().Style(filled).Children(func() {
		bar := ui.Box().BaseStyle(rowed, s.Gap(12), s.Padding(8, 16)).Style(s.Width(s.Fill))
		kit.Arrive(bar, kit.From{Y: -8, Fade: 1}, 0).Children(top)
		ui.Divider()
		ui.Column().Style(s.Grow(1)).Children(content)
		ui.Divider()
		foot := ui.Box().BaseStyle(rowed, s.Gap(12), s.Padding(6, 16)).Style(s.Width(s.Fill))
		kit.Arrive(foot, kit.From{Y: 8, Fade: 1}, 80*time.Millisecond).Children(status)
	})
}
