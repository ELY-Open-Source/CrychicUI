package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SegmentProgress is n segments filling in order.
func SegmentProgress(label string, n int, done func() int) ui.Element {
	const text = "feedback: SegmentProgress needs a label, n >= 1 and 0 <= done <= n"
	if label == "" || n < 1 {
		panic(text)
	}
	needed("SegmentProgress", label, "done", done)
	at := upTo(done, n, text)
	root := ui.Box().BaseStyle(across, s.Gap(4)).Style(filled).Role(ui.RoleProgress).Label(label).
		Range(0, float64(n), func() float64 { return float64(at.Get()) })
	return root.Children(func() {
		for i := range n {
			a := ui.Smooth
			a.Delay = time.Duration(i) * 60 * time.Millisecond
			fill := ui.AnimateTo(func() float32 { return unit(i < at.Get()) }, a)
			track(6, 0.75).Style(s.Width(s.Auto), s.Grow(1), s.Basis(0)).Children(func() {
				ui.Box().Style(lane, s.Background(s.Palette.Accent), share(fill.Get))
			})
		}
	})
}
