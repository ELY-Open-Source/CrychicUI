package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollFadeOptions tune a ScrollFade.
type ScrollFadeOptions struct {
	// Distance is how far to scroll until gone; 20 spaces.
	Distance float32
}

// ScrollFade fades content as state scrolls past it.
func ScrollFade(state *ui.ScrollState, o ScrollFadeOptions, content func()) ui.Element {
	if state == nil || content == nil {
		panic("motion: ScrollFade needs a scroll state and content")
	}
	d := positive("ScrollFade", "Distance", o.Distance, kit.Space(20))
	gone := func() float32 { return min(max(state.Y()/d(), 0), 1) }
	return ui.Box().Style(ui.LiveOpacity(func() float32 { return 1 - gone() }),
		ui.LivePose(func() s.Transform { return s.Transform{Y: -gone() * d() / 4} })).Children(content)
}
