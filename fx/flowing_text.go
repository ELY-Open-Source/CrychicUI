package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// FlowingText fills text with gradient stops that keep moving.
func FlowingText[V ui.StringValue](text V) ui.Element {
	return shining(text, 4*time.Second, func(p *ui.Painter, r ui.Rect, k float32, words func(col s.Color)) {
		t := p.Theme()
		o := shader.Options{Uniforms: map[string]any{"A": t.Accent, "B": t.Success, "Shift": k, "Flow": 1}}
		paint.Fill(p, r, o, func() { words(t.Text) })
	})
}
