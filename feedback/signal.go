package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Signal is four rising bars, strength 0 to 4.
func Signal(label string, strength func() int) ui.Element {
	const text = "feedback: Signal needs a label and a strength from 0 to 4"
	if label == "" {
		panic(text)
	}
	needed("Signal", label, "strength", strength)
	bars := upTo(strength, 4, text)
	root := ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(2), s.Height(16)).Style(atStart).
		Role(ui.RoleMeter).Label(label).Range(0, 4, func() float64 { return float64(bars.Get()) })
	return root.Children(func() {
		for i := range 4 {
			a := ui.Snappy
			a.Delay = time.Duration(i) * 50 * time.Millisecond
			lit := ui.AnimateTo(func() float32 { return unit(i < bars.Get()) }, a)
			rise := ui.Keyframes(grow, ui.KeyframeOptions{Delay: a.Delay})
			round := s.Radius(kit.Space(0.25))
			ui.Box().BaseStyle(s.Size(4, s.Length(4*(i+1)))).Style(round, s.Background(s.Palette.Text.Alpha(0.15))).Children(func() {
				ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Bottom(0), round, s.Background(s.Palette.Text),
					s.Height(func() s.Length { return s.Percent(100 * lit.Get() * rise.Get()) }))
			})
		}
	})
}
