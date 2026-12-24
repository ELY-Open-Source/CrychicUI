package geo

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinOptions tint the pin: accent, good, warning, bad.
type PinOptions struct {
	Tint int
	// OnClick runs as a press drops the pin again.
	OnClick func()
}

var (
	pinBase = s.Of(s.Align(s.Center), s.Gap(2), s.Padding(4))
	pinInks = [4]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	// fall is the pin's height in spacing units.
	fall = []ui.Keyframe{
		{Value: 8},
		{At: 300 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		{At: 380 * time.Millisecond, Value: 1.5, Ease: ui.EaseOut},
		{At: 460 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
	}
)

// Pin is a map pin that drops again; cue Drop.
func Pin(label string, o PinOptions) ui.Element {
	if strings.TrimSpace(label) == "" || o.Tint < 0 || o.Tint > 3 {
		panic(fmt.Sprintf("geo: Pin %q needs a label and tint 0 to 3", label))
	}
	drops, lift := 0, ui.Keyframes(fall)
	b := kit.Press(ui.ButtonBase().BaseStyle(pinBase).Label(label).Style(round(1), lit))
	kit.OnClick(b, sound.Drop, func() {
		drops++
		lift.Jump(fall[0].Value) // Play goes on from where it is
		lift.Play(fall)
		kit.Log("Pin", "dropped", "drops", drops)
		if o.OnClick != nil {
			o.OnClick()
		}
	})
	return b.Children(func() {
		box := ui.Box().BaseStyle(s.Size(40, 64)).Style(kept)
		box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			size, up := t.Space(4), lift.Peek()
			tip := r.Y + r.H - size*0.5
			shadow := float32(1) - min(1, up/8)*0.7
			var under ui.Path
			p.FillPath(under.Circle(r.X+r.W/2, tip, size*0.45*shadow), t.Text.Alpha(0.18*shadow))
			pin(p, r.X+r.W/2, tip-t.Space(up), size, pinInks[o.Tint], t.Background)
		}))
		repaint(box, lift.Get)
		capped(ui.Text(label), 30).Style(rem(0.72), bold)
	})
}
