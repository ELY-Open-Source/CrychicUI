package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SuccessState is a drawing check, title and action.
func SuccessState(title, text, label string, onAction func()) ui.Element {
	if title == "" {
		panic("feedback: SuccessState needs a title")
	}
	if label != "" {
		needed("SuccessState", title, "onAction", onAction)
	}
	sound.Play(sound.Success)
	kit.Log("SuccessState", "shown")
	return stage(title, text, action("SuccessState", "action", label, true, onAction), func() {
		drawn := ui.Keyframes(grow, ui.KeyframeOptions{Delay: 120 * time.Millisecond})
		mark := ui.Box().BaseStyle(discBase).Style(s.Radius(999), s.Background(s.Palette.Success.Alpha(0.12)))
		mark.Draw(func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.52).LineTo(r.X+r.W*0.45, r.Y+r.H*0.66).LineTo(r.X+r.W*0.71, r.Y+r.H*0.36)
			p.StrokePath(path.Trim(0, drawn.Peek()), r.W/16, s.Palette.Success)
		})
		ui.Effect(func() {
			drawn.Get()
			mark.Repaint()
		})
	})
}
