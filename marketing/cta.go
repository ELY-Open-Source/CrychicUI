package marketing

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CTAOptions word the band; Note shows under the action.
type CTAOptions struct{ Note string }

var (
	ctaBase = s.Of(across, s.Justify(s.Center), s.Gap(6), s.Padding(10, 20))
	ctaLook = s.Of(clipped, s.BorderWidth(0), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// CTA is a call-to-action band with one action; cue Tap.
func CTA[V ui.StringValue](title string, text V, act string, onAct func(), o CTAOptions) ui.Element {
	if blank(title) || blank(act) || onAct == nil {
		panic(fmt.Sprintf("marketing: CTA %q needs a title and an action", title))
	}
	more := str(text)
	drift := ui.Keyframes([]ui.Keyframe{{}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root := card(s.Gap(12), s.Padding(32, 20), s.Align(s.Center)).Style(ctaLook).Role(ui.RoleGroup)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius*1.5, func(p *ui.Painter, r ui.Rect) {
			var high, low ui.Path
			high.Circle(r.X+r.W*0.92, r.Y+r.H*(0.1+0.1*drift.Peek()), r.H*0.55)
			low.Circle(r.X+r.W*0.05, r.Y+r.H*(1-0.1*drift.Peek()), r.H*0.4)
			p.FillPath(&high, s.Palette.AccentText.Alpha(0.08))
			p.FillPath(&low, s.Palette.AccentText.Alpha(0.06))
		})(p, r)
	})
	repaint(root, drift.Get)
	return root.Children(func() {
		kit.Arrive(say(title, 1.5, bold, midText), kit.From{Y: 12, Fade: 1}, 0)
		ui.Show(func() bool { return more() != "" }, func() {
			say(more, 0.9, midText, s.TextColor(s.Palette.AccentText.Alpha(0.85))).BaseStyle(s.MaxWidth(440))
		})
		b := kit.Press(ui.ButtonBase().BaseStyle(ctaBase).Style(kept, pill, accented, washed(s.Palette.AccentText, s.Palette.SurfaceHover, 0.3)).
			Label(act).Group())
		kit.OnClick(b, sound.Tap, func() {
			kit.Log("CTA", "action")
			onAct()
		})
		kit.Arrive(b, rising, 150*time.Millisecond).Children(func() {
			say(act, 0.88, bold, line).BaseStyle(s.MaxWidth(240))
			glyph("arrow-right", 16).Style(nudged)
		})
		if o.Note != "" {
			say(o.Note, 0.74, midText, s.TextColor(s.Palette.AccentText.Alpha(0.75)))
		}
	})
}
