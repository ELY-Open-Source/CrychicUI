package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TurntableOptions tune a Turntable.
type TurntableOptions struct {
	// Size is the record's width; zero gives the default.
	Size float32
}

// Turntable spins a record while playing; the arm swings on.
func Turntable[B ui.BoolValue](label string, art *ui.Bitmap, playing B, o TurntableOptions) ui.Element {
	if label == "" {
		panic(fmt.Sprintf("media: Turntable %q needs a label", label))
	}
	on, d := flag("Turntable", label, playing), size("Turntable", label, o.Size, 48)
	pad, more, tail := kit.Space(4), kit.Space(20), kit.Space(8)
	root := ui.Box().Style(s.Width(func() float32 { return d() + more() }), s.Height(func() float32 { return d() + tail() }), s.NoShrink(true),
		s.Radius(kit.Radius(1)), sunk, edged).Role(ui.RoleImage).Label(label)
	return root.Children(func() {
		turn := spin(on, 0.55)
		disc := ui.Box().BaseStyle(center).Style(absolute, s.Left(pad), s.Top(pad), s.Size(d), pill, s.Background(kit.Shade(0.88)),
			ui.LivePose(func() s.Transform { return s.Transform{Rotate: 360 * turn.Get()} }))
		disc.Draw(func(p *ui.Painter, r ui.Rect) { kit.Inside(r.W/2, grooves)(p, r) })
		disc.Children(func() { cover(art, times(d, 0.36)).Style(pill) })
		ui.Box().BaseStyle(s.Size(22, 22)).Style(absolute, s.Right(kit.Space(2.25)), s.Top(kit.Space(2.25)), pill, s.Background(s.Palette.Border))
		ui.Box().BaseStyle(s.Width(6)).Style(absolute, s.Right(kit.Space(5)), s.Top(pad), s.Height(times(d, 0.72)), pill,
			s.Background(s.Palette.TextMuted), s.Origin(0.5, 0), bouncy, s.When(on, s.Rotate(26))).Children(func() {
			ui.Box().BaseStyle(s.Size(14, 20)).Style(absolute, s.Bottom(0), s.Left(kit.Space(-1)), s.Radius(kit.Space(0.75)), s.Background(s.Palette.Text))
		})
	})
}

// grooves draws a record's rings and its mark.
func grooves(p *ui.Painter, r ui.Rect) {
	t := p.Theme()
	light, cx, cy := bright(t), r.X+r.W/2, r.Y+r.H/2
	for k := range 6 {
		var ring ui.Path
		ring.Circle(cx, cy, r.W*(0.24+0.04*float32(k)))
		p.StrokePath(&ring, 1, light.Alpha(0.1))
	}
	d := t.Space(1.5)
	p.Fill(ui.Rect{X: cx - d/2, Y: r.Y + r.H*0.06, W: d, H: d}, light.Alpha(0.35), d/2)
}
