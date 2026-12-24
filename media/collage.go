package media

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CollageOptions tune a Collage.
type CollageOptions struct {
	// Gap between images; zero gives the default.
	Gap float32
	// Height of the collage; zero gives the default.
	Height float32
}

// Collage sets one large image beside the rest.
func Collage[V ui.ListValue[Photo]](label string, images V, o CollageOptions) ui.Element {
	all := pictures("Collage", label, images)
	gap, height := size("Collage", label, o.Gap, 2), size("Collage", label, o.Height, 64)
	tile := func(p Photo) ui.Element {
		i := place(ui.Untrack(all), photoID, p.ID)
		e := ui.Box().Style(s.Radius(kit.Radius(1)), clip, sunk).Children(func() { shot(p.Image) })
		return kit.Arrive(e, kit.From{Fade: 1, Scale: 0.96}, time.Duration(i)*50*time.Millisecond)
	}
	first := func() []Photo { return all()[:min(1, len(all()))] }
	rest := func() []Photo { return all()[min(1, len(all())):] }
	return group(ui.Row(), label).Style(wide, s.Height(height), s.Gap(gap), s.Align(s.Stretch)).Children(func() {
		ui.For(first, photoID, func(p Photo) { tile(p).Style(s.Grow(2), s.Basis(0), s.MinWidth(0)) })
		ui.Show(func() bool { return len(rest()) > 0 }, func() {
			ui.Column().Style(share, s.Gap(gap)).Children(func() {
				ui.For(rest, photoID, func(p Photo) { tile(p).Style(wide, s.Grow(1), s.Basis(0), s.MinHeight(0)) })
			})
		})
	})
}
