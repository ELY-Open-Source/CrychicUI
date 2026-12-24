package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// GradientText fills text from accent to success; it rises in.
func GradientText[V ui.StringValue](text V) ui.Element {
	// Shader-filled text ignores opacity, so its colors fade.
	fade := ui.Keyframes([]ui.Keyframe{{}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
		ui.KeyframeOptions{NonMotion: true})
	root := filled(text, func(p *ui.Painter, r ui.Rect, words func(col s.Color)) {
		t := p.Theme()
		o := shader.Options{Uniforms: map[string]any{"A": t.Accent.Alpha(fade.Peek()), "B": t.Success.Alpha(fade.Peek())}}
		paint.Fill(p, r, o, func() { words(t.Text) })
	})
	ui.Effect(func() {
		fade.Get()
		root.Repaint()
	})
	return kit.Arrive(root, kit.From{Y: 8}, 0)
}
