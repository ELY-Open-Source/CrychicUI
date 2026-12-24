package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilmstripOptions tune a Filmstrip.
type FilmstripOptions struct {
	// Height of a frame; zero gives the default.
	Height float32
}

// Filmstrip shows frames on film under a playhead at pos.
func Filmstrip[V ui.ListValue[Photo]](label string, frames V, pos func() time.Duration, total time.Duration, o FilmstripOptions) ui.Element {
	all := pictures("Filmstrip", label, frames)
	bad := fmt.Sprintf("media: Filmstrip %q needs a total above 0 and pos within it", label)
	if total <= 0 || pos == nil {
		panic(bad)
	}
	at := checked(pos, func(d time.Duration) bool { return d >= 0 && d <= total }, bad)
	tall, band, space := size("Filmstrip", label, o.Height, 16), kit.Space(3), kit.Space(1)
	strip := ui.Row().Style(wide, s.Height(func() float32 { return tall() + 2*band() }), s.Gap(space), s.PaddingY(band), s.PaddingX(space),
		s.Radius(kit.Radius(1)), s.Background(kit.Shade(0.86))).Role(ui.RoleImage).Label(label)
	strip.Draw(rounded(func(p *ui.Painter, r ui.Rect) {
		t := p.Theme()
		hole, edge, ink := t.Space(1.5), t.Space(3), bright(t).Alpha(0.6)
		for x := r.X + hole; x+hole <= r.X+r.W; x += hole * 2.5 {
			p.Fill(ui.Rect{X: x, Y: r.Y + (edge-hole)/2, W: hole, H: hole}, ink, hole*0.3)
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - edge + (edge-hole)/2, W: hole, H: hole}, ink, hole*0.3)
		}
	}))
	head := ui.AnimateTo(func() float32 { return float32(at.Get().Seconds() / total.Seconds()) }, ui.Snappy)
	return strip.Children(func() {
		ui.For(all, photoID, func(f Photo) {
			i := place(ui.Untrack(all), photoID, f.ID)
			fr := ui.Box().Style(share, s.Height(tall), s.Radius(kit.Space(0.5)), clip).Children(func() { shot(f.Image) })
			kit.Arrive(fr, kit.From{Fade: 1, X: 8}, time.Duration(i)*30*time.Millisecond)
		})
		ui.Box().Style(absolute, s.Top(0), s.Bottom(0), s.InsetStart(percent(head.Get)), s.Width(kit.Space(0.5)),
			s.MarginStart(kit.Space(-0.25)), s.Background(s.Palette.Accent))
	})
}
