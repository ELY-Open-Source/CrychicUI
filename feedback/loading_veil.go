package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadingVeilOptions tune a LoadingVeil.
type LoadingVeilOptions struct {
	// Label names the spinner; "Loading" when empty.
	Label string
}

// LoadingVeil dims its content under a spinner while loading.
func LoadingVeil[V ui.BoolValue](loading V, o LoadingVeilOptions, content func()) ui.Element {
	if content == nil {
		panic("feedback: LoadingVeil needs content")
	}
	def(&o.Label, "Loading")
	needed("LoadingVeil", o.Label, "loading", loading)
	return ui.Box().Style(s.Radius(kit.Radius(1)), s.Overflow(s.Clip)).Children(func() {
		content()
		ui.Show(loading, func() {
			// It takes the pointer, which keeps clicks off the content.
			veil := ui.Box().BaseStyle(centered).Style(over, fade, s.Background(s.Palette.Background.Alpha(0.7))).OnHover(func(bool) {})
			kit.Arrive(veil, kit.From{Fade: 1}, 0).Children(func() { Spin(o.Label, SpinOptions{}) })
		})
	})
}
