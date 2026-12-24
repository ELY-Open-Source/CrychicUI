package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeLeftBar is a bar draining until ends, total long.
func TimeLeftBar(label string, ends func() time.Time, total time.Duration) ui.Element {
	if label == "" || total <= 0 {
		panic("feedback: TimeLeftBar needs a label and a positive total")
	}
	needed("TimeLeftBar", label, "ends", ends)
	until := ui.NewMemo(ends)
	left := countdown(until)
	root := ui.Box().BaseStyle(s.Height(6)).Style(filled, s.Radius(kit.Space(0.75)), s.Background(s.Palette.Border)).
		Role(ui.RoleProgress).Label(label).
		Range(0, total.Seconds(), func() float64 { return min(float64(left.Get()), total.Seconds()) })
	rtl := mirrored(root)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		rest := min(max(until.Peek().Sub(p.Now()), 0), total)
		if rest > 0 {
			p.AnimationFrame()
		}
		k, t := float32(rest)/float32(total), p.Theme()
		col := t.Resolve(t.Accent)
		if k < 0.2 {
			col = col.Mix(t.Resolve(t.Danger), 1-k/0.2)
		}
		rad, w, x := r.H/2, r.W*k, r.X
		if rtl() {
			x = r.X + r.W - w
		}
		p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, col, rad)
	})
	ui.Effect(func() {
		until.Get()
		root.Repaint()
	})
	return root
}
