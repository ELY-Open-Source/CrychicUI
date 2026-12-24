package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LetterPull drops the letters of text in from above, staggered.
func LetterPull[V ui.StringValue](text V) ui.Element {
	read, c := words(text, "motion: LetterPull needs text"), ui.Current()
	return ui.Box().Children(func() {
		ui.DynamicOn(read, func(text string) {
			line, start := letters(func() string { return text }), c.Now()
			e := ui.Box().Role(ui.RoleText).Label(text).
				Style(s.Width(func() float32 { return line.Get().w }), s.Height(func() float32 { return line.Get().h }))
			ui.Effect(func() {
				line.Get()
				e.Repaint()
			})
			e.Draw(func(p *ui.Painter, r ui.Rect) {
				moving, drop := false, p.Theme().Space(4)
				for i, g := range line.Peek().letters {
					k := float32(1)
					if !p.ReduceMotion() {
						el := p.Now().Sub(start) - time.Duration(i)*30*time.Millisecond
						k = ui.EaseOut(min(max(float32(el)/float32(250*time.Millisecond), 0), 1))
					}
					moving = moving || k < 1
					if k > 0 {
						p.Text(g.shape, r.X+g.x, r.Y-(1-k)*drop, s.Palette.Text.Alpha(k))
					}
				}
				if moving {
					p.AnimationFrame()
				}
			})
		})
	})
}
