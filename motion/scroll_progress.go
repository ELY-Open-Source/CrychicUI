package motion

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollProgress is a bar that fills as state scrolls down.
func ScrollProgress(label string, state *ui.ScrollState) ui.Element {
	if label == "" || state == nil {
		panic("motion: ScrollProgress needs a label and a scroll state")
	}
	done := func() float32 {
		if state.MaxY() <= 0 {
			return 0
		}
		return min(max(state.Y()/state.MaxY(), 0), 1)
	}
	k := ui.AnimateTo(done, ui.Snappy)
	root := ui.Box().BaseStyle(s.Height(4)).Style(s.Width(s.Fill), s.Background(s.Palette.Border)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, func() float64 { return float64(done()) })
	return root.Children(func() {
		ui.Box().Style(over, s.Top(0), s.Bottom(0), s.InsetStart(0), s.Background(s.Palette.Accent),
			s.Width(func() s.Length { return s.Percent(100 * k.Get()) }))
	})
}
