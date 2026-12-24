package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fall      = ui.Animation{Duration: 700 * time.Millisecond, Ease: ui.EaseIn}
	meterBase = s.Of(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(2), s.Height(20))
)

// LevelMeter is audio-style level bars whose peak falls back.
func LevelMeter[V ui.FloatValue](label string, level V) ui.Element {
	v := fraction("LevelMeter", ui.Untrack(named("LevelMeter", label)), "level", level)
	const n = 12
	shown := eases(v, ui.Animation{Duration: 60 * time.Millisecond})
	held := ui.NewAnimated(shown.Peek(), fall)
	ui.Watch(v.Get, func(v, _ float64) {
		if to := float32(v); to >= held.Peek() {
			held.Jump(to)
		} else {
			held.Set(to)
		}
	})
	root := ui.Box().BaseStyle(meterBase).Style(atStart).Role(ui.RoleMeter).Label(label).Range(0, 1, v)
	return root.Children(func() {
		for i := range n {
			at := float32(i+1) / n
			tint := s.Palette.Success
			switch {
			case at > 0.9:
				tint = s.Palette.Danger
			case at > 0.7:
				tint = s.Palette.Warning
			}
			lit := ui.NewMemo(func() bool {
				now, peak := shown.Get(), held.Get()
				return now >= at || peak >= at && peak < at+1.0/n
			})
			ui.Box().BaseStyle(s.Width(6), s.Height(4+16*at)).Style(s.Radius(kit.Space(0.25)), s.Background(func() s.Color {
				if lit.Get() {
					return tint
				}
				return tint.Alpha(0.15)
			}))
		}
	})
}
