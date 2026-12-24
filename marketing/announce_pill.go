package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	announceBase = s.Of(across, s.Justify(s.Center), s.Gap(8), s.Padding(4, 12, 4, 4))
	announceTag  = s.Of(kept, pill, bold, s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent))
)

// AnnouncePill is a tagged news link; cue Tap.
func AnnouncePill(tag, text string, onOpen func()) ui.Element {
	if blank(tag) || blank(text) {
		panic(fmt.Sprintf("marketing: AnnouncePill %q needs a tag and text", text))
	}
	need("AnnouncePill", text, "onOpen", onOpen)
	b := kit.Press(ui.ButtonBase().BaseStyle(announceBase).Style(kept, pill, quietLook).Label(text).Group())
	sheen := ui.Keyframes([]ui.Keyframe{{}, {At: 400 * time.Millisecond}, {At: 1300 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
	b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if at := sheen.Peek(); at > 0 && at < 1 {
			w := r.H * 2
			p.Fill(ui.Rect{X: r.X - w + (r.W+w)*at, Y: r.Y, W: w, H: r.H}, s.Palette.Accent.Alpha(0.12), 0)
		}
	}))
	repaint(b, sheen.Get)
	kit.OnClick(b, sound.Tap, func() {
		kit.Log("AnnouncePill", "opened")
		onOpen()
	})
	return kit.Arrive(b, rising, 0).Children(func() {
		say(tag, 0.7, announceTag).BaseStyle(s.Padding(2, 8))
		say(text, 0.8, line).BaseStyle(s.MaxWidth(320))
		glyph("arrow-right", 14).Style(muted, nudged)
	})
}
