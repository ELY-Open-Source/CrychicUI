package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CassetteOptions tune a Cassette.
type CassetteOptions struct {
	// Width of the tape; zero gives the default.
	Width float32
}

// Cassette turns its reels while playing.
func Cassette[B ui.BoolValue](label, title string, playing B, o CassetteOptions) ui.Element {
	if label == "" {
		panic(fmt.Sprintf("media: Cassette %q needs a label", label))
	}
	on, w := flag("Cassette", label, playing), size("Cassette", label, o.Width, 64)
	h := times(w, 0.62)
	root := ui.Box().Style(s.Width(w), s.Height(h), s.NoShrink(true), s.Radius(kit.Radius(1)), sunk, edged).Role(ui.RoleImage).Label(label)
	turn := spin(on, 0.8)
	root.Draw(rounded(func(p *ui.Painter, r ui.Rect) { tape(p, r, float64(turn.Peek())) }))
	ui.Effect(func() {
		turn.Get()
		root.Repaint()
	})
	return root.Children(func() {
		ui.Row().Style(absolute, s.Left(0), s.Right(0), s.Top(times(h, 0.14)), s.Justify(s.Center)).Children(func() {
			ui.Text(title).Style(single, bold, s.FontSize(kit.Rem(0.8)))
		})
	})
}

// tape draws the label, window, reels and base.
func tape(p *ui.Painter, r ui.Rect, turn float64) {
	t := p.Theme()
	p.Fill(ui.Rect{X: r.X + r.W*0.08, Y: r.Y + r.H*0.1, W: r.W * 0.84, H: r.H * 0.52}, t.Background, t.Radius)
	win := ui.Rect{X: r.X + r.W*0.24, Y: r.Y + r.H*0.32, W: r.W * 0.52, H: r.H * 0.24}
	p.Fill(win, kit.Shade(0.75), win.H/2)
	rad := win.H * 0.42
	for _, cx := range []float32{win.X + win.H/2, win.X + win.W - win.H/2} {
		cy := win.Y + win.H/2
		p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, t.Background, rad)
		for j := range 6 {
			a := 2 * math.Pi * (turn + float64(j)/6)
			dx, dy := float32(math.Cos(a)), float32(math.Sin(a))
			var spoke ui.Path
			spoke.MoveTo(cx+dx*rad*0.3, cy+dy*rad*0.3).LineTo(cx+dx*rad*0.82, cy+dy*rad*0.82)
			p.StrokePath(&spoke, t.Space(0.5), t.TextMuted)
		}
	}
	var base ui.Path
	base.MoveTo(r.X+r.W*0.2, r.Y+r.H).LineTo(r.X+r.W*0.27, r.Y+r.H*0.8).LineTo(r.X+r.W*0.73, r.Y+r.H*0.8).
		LineTo(r.X+r.W*0.8, r.Y+r.H).Close()
	p.FillPath(&base, t.SurfaceHover)
	p.StrokePath(&base, 1, t.Border)
}
