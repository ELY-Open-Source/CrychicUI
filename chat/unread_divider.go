package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var passing = ui.Animate(&ui.Transition{Animation: ui.Smooth})

// UnreadDivider is a "new messages" line that fades.
func UnreadDivider(label string) ui.Element {
	if label == "" {
		panic("chat: UnreadDivider needs a label")
	}
	seen := ui.NewSignal(false)
	ui.OnCleanup(ui.Current().After(3*time.Second, func() { seen.Set(true) }))
	return ui.Box().BaseStyle(dividerBase).Style(filled, passing, s.When(seen, s.Opacity(0))).Children(func() {
		rule(s.Palette.Accent.Alpha(0.4))
		ui.Text(label).Style(bold, accent, oneLine, rem(0.8))
		rule(s.Palette.Accent.Alpha(0.4))
	})
}
