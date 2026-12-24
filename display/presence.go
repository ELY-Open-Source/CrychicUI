package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	presenceBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(6))
	smallDot     = s.Of(s.Size(8, 8), s.Radius(999))
)

// Presence is a status dot and caller's label.
func Presence[L ui.StringValue](status func() PresenceStatus, label L) ui.Element {
	read := text(label, "Presence", "label")
	need(status, named("Presence", ui.Untrack(read)), "status")
	const bad = "display: Presence needs a status and label"
	now, shown := checked(status, PresenceStatus.known, bad), checked(read, filledText, bad)
	return ui.Box().BaseStyle(presenceBase).Children(func() {
		ui.Box().BaseStyle(smallDot, recolor).Style(s.Background(func() s.Color { return now.Get().color() }))
		ui.Text(shown).ContentTransition(ui.ContentTransition{})
	})
}
