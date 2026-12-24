package fx

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Confetti bursts falling, spinning pieces over content when run changes.
func Confetti(run func() uint64, content func()) ui.Element {
	if run == nil {
		panic("fx: Confetti requires non-nil run")
	}
	const n = 40
	o := show{name: "Confetti", event: "burst", life: 1600 * time.Millisecond}
	return burst(run, content, o, func(p *ui.Painter, r ui.Rect, k float32) {
		t := p.Theme()
		cols, w, h := palette(t), t.Space(1.5), t.Space(0.75)
		for i := range n {
			vx, vy := (rnd(i, 1)-0.5)*r.W*1.2, -(0.3+0.5*rnd(i, 2))*r.H*2
			x := r.X + r.W/2 + vx*k
			y := r.Y + r.H*0.4 + vy*k + 2*r.H*k*k
			turn := 720 * k * (rnd(i, 3) - 0.5) * 2
			col := cols[i%len(cols)].Alpha(1 - k*k*k)
			p.Transform(ui.Rotation(turn).Around(x, y), func() {
				p.Fill(ui.Rect{X: x - w/2, Y: y - h/2, W: w, H: h}, col, 0)
			})
		}
	})
}
