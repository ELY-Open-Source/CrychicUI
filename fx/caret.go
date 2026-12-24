package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caret is a blinking text caret one line tall.
func Caret() ui.Element {
	return ui.Box().BaseStyle(s.Width(2)).Style(s.Height(kit.Rem(1.25)), s.NoShrink(true)).
		Draw(loops(1060*time.Millisecond, func(p *ui.Painter, r ui.Rect, k float32) {
			if t := p.Theme(); k < 0.55 {
				p.Fill(r, t.Accent, t.Space(0.25))
			}
		}))
}
