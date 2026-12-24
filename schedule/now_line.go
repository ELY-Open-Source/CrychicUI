package schedule

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	nowBase = s.Padding(2, 8)
	nowDot  = s.Of(s.Size(10), s.MarginStart(-2))
	nowRule = s.Of(s.Height(2), s.MarginStart(-2))
)

// NowLine shows a line at now, read again each second.
func NowLine(now func() time.Time) ui.Element {
	if now == nil {
		panic("schedule: NowLine needs current time")
	}
	at := follows(func() time.Time {
		v := now()
		if v.IsZero() {
			panic("schedule: NowLine needs current time")
		}
		return v
	}, func(v time.Time) time.Duration { return time.Second - time.Duration(v.Nanosecond()) })
	root := ui.Row().Style(filled).Role(ui.RoleGroup)
	return kit.Arrive(root, kit.From{X: -16, Fade: 1}, 0).Children(func() {
		red := s.Background(s.Palette.Danger)
		ui.Row().Style(kept, round, red).BaseStyle(across, nowBase).Children(func() {
			kit.Numeric(func() string { return at.Get().Format("15:04:05") }).Style(rem(0.7), bold, s.TextColor(s.Palette.AccentText))
		})
		ui.Box().BaseStyle(nowDot).Style(kept, round, red, s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Background))
		line := ui.Box().BaseStyle(nowRule).Style(s.Grow(1), red)
		kit.Arrive(line, kit.From{X: -32, Fade: 1}, 120*time.Millisecond)
	})
}
