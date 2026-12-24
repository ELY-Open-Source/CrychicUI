package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var wipe = replay(600*time.Millisecond, ui.EaseInOut)

// Wipe reveals text by a moving clip; run replays it.
func Wipe[V ui.StringValue](run func() uint64, text V) ui.Element {
	read := words(text, "motion: Wipe needs text")
	k := replays("Wipe", run, wipe)
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		ui.Text(read).Role(ui.RoleNone).Style(s.NoWrap(true), s.Opacity(0))
		ui.Box().Style(over, s.Top(0), s.Bottom(0), s.InsetStart(0), s.Overflow(s.ClipX),
			s.Width(func() s.Length { return s.Percent(100 * k.Get()) })).Children(func() {
			ui.Text(read).Style(s.NoWrap(true))
		})
	})
}
