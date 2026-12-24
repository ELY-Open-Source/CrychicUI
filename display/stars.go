package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarsOptions tune Stars.
type StarsOptions struct {
	// Max is the rating scale; zero is five.
	Max int
}

var (
	starsBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(4))
	starFill  = s.Of(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Height(16), s.Overflow(s.ClipX))
	starOn    = s.Of(s.Size(16, 16), s.TextColor(s.Palette.Warning))
	starOff   = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.TextColor(s.Palette.Border))
)

// Stars is a read-only rating with halves and staggered fills.
func Stars[V ui.FloatValue](rating V, o StarsOptions) ui.Element {
	if o.Max == 0 {
		o.Max = 5
	}
	const bad = "display: Stars rating must fit the scale"
	if o.Max < 0 {
		panic(bad)
	}
	at := checked(number(rating, "Stars", "rating"), func(v float64) bool { return v >= 0 && v <= float64(o.Max) }, bad)
	return ui.Box().BaseStyle(starsBase).Role(ui.RoleMeter).Range(0, float64(o.Max), at).Children(func() {
		whole := kit.Space(4)
		for i := range o.Max {
			star := ui.Box().BaseStyle(s.Size(16, 16))
			kit.Arrive(star, kit.From{Scale: 0.5, Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Icon(icon.Must("star")).Style(starOff)
				ui.Box().BaseStyle(starFill).Style(s.Width(func() float32 {
					return whole() * min(1, max(0, float32(at.Get())-float32(i)))
				})).Children(func() { ui.Icon(icon.Filled("star")).BaseStyle(starOn, s.NoShrink(true)) })
			})
		}
	})
}
