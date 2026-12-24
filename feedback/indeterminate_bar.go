package feedback

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IndeterminateBar is a segment sliding along a track.
func IndeterminateBar(label string) ui.Element {
	named("IndeterminateBar", label)
	root := ui.Box().BaseStyle(s.Height(6)).Style(filled, s.Radius(kit.Space(0.75)), s.Background(s.Palette.Border)).
		Role(ui.RoleProgress).Label(label).Range(0, 1, -1)
	rtl := mirrored(root)
	return root.Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		phase := float32(p.Now().UnixMilli()%1400) / 1400
		w, rad := r.W*0.3, r.H/2
		x := r.X - w + (r.W+w)*phase
		if rtl() {
			x = r.X + r.W - (r.W+w)*phase
		}
		p.Clip(r, rad, func() { p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, s.Palette.Accent, rad) })
	})
}
