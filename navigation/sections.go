package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	sectionsBase = s.Of(upward, s.Gap(24), s.Padding(12))
	sectionBase  = s.Of(upward, s.Gap(8))
)

// sectioned builds titled sections in a scroll that st tracks.
func sectioned(st *ui.ScrollState, titles []string, section func(title string)) (tops func() []float32) {
	var secs []ui.Element
	ui.ScrollView().Style(s.Grow(1)).TrackScroll(st).Children(func() {
		ui.Column().BaseStyle(sectionsBase).Style(fill).Children(func() {
			for _, title := range titles {
				secs = append(secs, ui.Column().BaseStyle(sectionBase).Style(fill).Children(func() {
					ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
					section(title)
				}))
			}
		})
	})
	return func() []float32 {
		out := make([]float32, len(secs))
		for i, e := range secs {
			e.Size().Get()
			out[i] = e.LayoutBounds().Y - secs[0].LayoutBounds().Y
		}
		return out
	}
}
