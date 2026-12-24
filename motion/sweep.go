package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sweep = replay(500*time.Millisecond, ui.EaseInOut)

// Sweep marks text on first build and each run change.
func Sweep[V ui.StringValue](run func() uint64, text V) ui.Element {
	read := words(text, "motion: Sweep needs text")
	k := replays("Sweep", run, sweep)
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		ui.Box().Style(over, s.InsetStart(0), s.Bottom(0), s.Height(s.Percent(45)), s.Radius(kit.Space(0.5)),
			s.Width(func() s.Length { return s.Percent(100 * k.Get()) }), s.Background(s.Palette.Warning.Alpha(0.4)))
		ui.Text(read)
	})
}
