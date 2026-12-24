package display

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelOptions tune a Level.
type LevelOptions struct {
	// Label precedes the level number.
	Label string
}

var (
	levelBase = s.Of(s.Width(s.Fill), s.Gap(4))
	trackBase = s.Of(s.Width(s.Fill), s.Height(8), s.Radius(999), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	fillBase  = s.Of(s.Height(8), s.Radius(999), s.Background(s.Palette.Accent))
)

// Level pairs a level number with a progress bar.
func Level[P ui.FloatValue](level func() int, progress P, o LevelOptions) ui.Element {
	if o.Label == "" {
		o.Label = "Level"
	}
	who := named("Level", o.Label)
	need(level, who, "level")
	const bad = "display: Level needs a nonnegative level and progress"
	n := checked(level, natural, bad)
	at := checked(number(progress, who, "progress"), func(v float64) bool { return v >= 0 && v <= 1 }, bad)
	shown := ui.AnimateTo(func() float32 { return float32(at.Get()) }, ui.Snappy)
	return ui.Column().BaseStyle(levelBase).Children(func() {
		title := ui.Text(func() string { return fmt.Sprintf("%s %d", o.Label, n.Get()) }).Style(s.FontWeight(s.Bold))
		ui.Box().BaseStyle(trackBase).Role(ui.RoleProgress).LabelledBy(title).Range(0, 1, at).Children(func() {
			ui.Box().BaseStyle(fillBase).Style(s.Width(func() s.Length { return s.Percent(shown.Get() * 100) }))
		})
	})
}
