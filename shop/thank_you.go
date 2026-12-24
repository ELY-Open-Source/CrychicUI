package shop

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThankYouOptions word the card; Order takes the number.
type ThankYouOptions struct{ Title, Order, Note string }

// ThankYou confirms an order with check and confetti; cue Success.
func ThankYou(number string, o ThankYouOptions) ui.Element {
	if number == "" {
		panic("shop: ThankYou needs an order number")
	}
	def(&o.Title, "Thank you for your order")
	def(&o.Order, "Order %s")
	sound.Play(sound.Success)
	kit.Log("ThankYou", "confirmed")
	root := kit.Card().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(20, 16)).Style(filled).Role(ui.RoleGroup)
	burst := ui.Keyframes([]ui.Keyframe{{}, {At: 250 * time.Millisecond}, {At: 1100 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	var check ui.Element
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, _ ui.Rect) { confetti(p, check.LayoutBounds(), burst.Peek()) })(p, r)
	})
	repaint(root, burst.Get)
	return kit.Arrive(root, kit.From{Scale: 0.96, Fade: 1}, 0).Children(func() {
		check = ui.Box().BaseStyle(s.Size(56, 56)).Style(pill, s.Background(s.Palette.Success.Alpha(0.15)))
		kit.Arrive(check, kit.From{Scale: 0.6, Fade: 1}, 0)
		drawn := ui.Keyframes([]ui.Keyframe{{}, {At: 150 * time.Millisecond}, {At: 550 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		check.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			var path ui.Path
			path.MoveTo(r.X+r.W*0.3, r.Y+r.H*0.52).LineTo(r.X+r.W*0.45, r.Y+r.H*0.66).LineTo(r.X+r.W*0.7, r.Y+r.H*0.36)
			p.StrokePath(path.Trim(0, drawn.Peek()), r.W/14, s.Palette.Success)
		}))
		repaint(check, drawn.Get)
		ui.Text(o.Title).BaseStyle(s.Padding(4, 0, 0, 0)).Style(bold, size(1.3), s.TextAlign(s.Center), filled)
		kit.Numeric(fmt.Sprintf(o.Order, number)).BaseStyle(s.Padding(4, 12)).Style(size(0.85), bold, pill, s.Background(s.Palette.Surface))
		if o.Note != "" {
			kit.Muted(o.Note).Style(size(0.85), s.TextAlign(s.Center), filled)
		}
	})
}

// confetti throws sixteen dots out from around the check.
func confetti(p *ui.Painter, check ui.Rect, k float32) {
	if k <= 0 || k >= 1 {
		return
	}
	inks := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	cx, cy, side := check.X+check.W/2, check.Y+check.H/2, check.W
	for i := range 16 {
		a := float64(i)*math.Pi/8 + 0.2
		d := side*0.6 + side*18/14*k*float32(1+i%3)/3
		w := side * 1.5 / 14 * (1 - k)
		x, y := cx+d*float32(math.Cos(a)), cy+d*float32(math.Sin(a))
		p.Fill(ui.Rect{X: x - w/2, Y: y - w/2, W: w, H: w}, inks[i%4].Alpha(1-k), 999)
	}
}
