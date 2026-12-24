package agent

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	canvasLook = s.Of(filled, s.AspectRatio(1.5))
	promptBase = s.Of(s.Gap(8), s.Padding(8, 12, 12))
)

// ImageGenerating is a sheen placeholder with a percent.
func ImageGenerating[V ui.FloatValue](prompt string, progress V) ui.Element {
	bad := fmt.Sprintf("agent: ImageGenerating %q needs a prompt and progress from 0 to 1", prompt)
	now := valid(num(progress), func(v float64) bool { return prompt != "" && v >= 0 && v <= 1 }, func(float64) string { return bad })
	c := ui.Current()
	busy := ui.NewMemo(func() bool { return now.Get() < 1 && !c.Preferences().ReduceMotion })
	root := ui.Column().Style(panel, s.Radius(kit.Radius(2)), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).
		Role(ui.RoleProgress).Label(prompt).Range(0, 1, now)
	return root.Children(func() {
		canvas, sheen := ui.Box().BaseStyle(centered).Style(canvasLook), looping(busy.Get, 1600*time.Millisecond)
		repaint(canvas, func() {
			busy.Get()
			sheen.Get()
		})
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			if !busy.Peek() {
				return
			}
			band := r.W / 3
			x := r.X - band + sheen.Peek()*(r.W+2*band)
			for i, a := range []float32{0.03, 0.06, 0.03} {
				p.Fill(ui.Rect{X: x + float32(i)*band/3, Y: r.Y, W: band / 3, H: r.H}, s.Palette.Text.Alpha(a), 0)
			}
		}))
		canvas.Children(func() {
			ui.Column().BaseStyle(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icon.Must("image")).Style(s.Size(kit.Space(8)), muted)
				kit.Numeric(func() string { return fmt.Sprintf("%.0f%%", now.Get()*100) }).Style(bold, rem(1.3))
			})
		})
		ui.Column().BaseStyle(promptBase).Style(filled, s.Background(s.Palette.Background)).Children(func() {
			note(prompt, 0.8)
			bar(now.Get, always(s.Palette.Accent))
		})
	})
}
