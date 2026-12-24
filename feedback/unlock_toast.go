package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shine        = []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}
	unlockMotion = leaving(gone, s.Scale(0.95), s.Opacity(0))
)

// UnlockToast is an achievement toast with a shine passing once.
func UnlockToast(title, text string, open *ui.Signal[bool]) ui.Element {
	if title == "" || open == nil {
		panic("feedback: UnlockToast needs a title and open state")
	}
	gold := s.Palette.Warning
	return ui.Column().Style(s.Align(s.Start)).Children(func() {
		ui.Show(open, func() {
			sound.Play(sound.Success)
			kit.Log("UnlockToast", "shown")
			card := toastFace(ui.Box()).Style(s.Align(s.Center), s.Overflow(s.Clip), unlockMotion).Role(ui.RoleStatus).Label(title)
			pass := ui.Keyframes(shine, ui.KeyframeOptions{Delay: 200 * time.Millisecond})
			band := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: gold.Alpha(0), At: 0}, {Color: gold.Alpha(0.25), At: 0.5}, {Color: gold.Alpha(0), At: 1}}}
			card.DrawOver(func(p *ui.Painter, r ui.Rect) {
				k := pass.Peek()
				if k <= 0 || k >= 1 {
					return
				}
				kit.Inside(p.Theme().Radius+2, func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.35
					p.FillGradient(ui.Rect{X: r.X - w + (r.W+w)*k, Y: r.Y, W: w, H: r.H}, band, 0)
				})(p, r)
			})
			ui.Effect(func() {
				pass.Get()
				card.Repaint()
			})
			kit.Arrive(card, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
				ui.Box().BaseStyle(centered, s.Size(40, 40)).
					Style(s.NoShrink(true), s.Radius(999), s.Background(gold.Alpha(0.16)), s.TextColor(gold)).
					Children(func() { ui.Icon(icon.Must("trophy")).Style(s.Size(kit.Space(5))) })
				ui.Column().BaseStyle(s.Gap(2)).Style(s.Grow(1)).Children(func() {
					ui.Text(title).Style(bold)
					if text != "" {
						kit.Muted(text)
					}
				})
			})
		})
	})
}
