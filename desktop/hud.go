package desktop

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	hudBase = s.Of(centered, s.Width(192), s.Gap(12), s.Padding(16))
	hudLook = s.Of(edged, s.Background(s.Palette.SurfaceHover.Alpha(0.94)),
		s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.Palette.Text.Alpha(0.12)}), ui.Animate(&ui.Transition{Animation: ui.Smooth}))
)

// hud shows a level in segments; it fades after changes.
func hud(label string, mark func() string, level *ui.Memo[float32]) ui.Element {
	shown, show := pulse(1500*time.Millisecond, true)
	ui.Watch(level.Get, func(_, _ float32) { show() })
	n := func() int { return int(math.Round(float64(level.Get()) * 16)) }
	root := ui.Column().BaseStyle(hudBase).Style(hudLook, rounded(2.5), s.When(func() bool { return !shown.Get() }, s.Opacity(0))).
		Role(ui.RoleStatus).Label(label)
	return root.Children(func() {
		glyph(mark, 32).Style(s.TextColor(s.Palette.Text))
		ui.Row().BaseStyle(across, s.Gap(2)).Style(filled).Children(func() {
			for i := range 16 {
				ui.Box().BaseStyle(s.Height(6)).Style(s.Grow(1), s.Basis(0), pill, eased, s.Background(s.Palette.Border),
					s.When(func() bool { return i < n() }, s.Background(s.Palette.Text)))
			}
		})
	})
}
