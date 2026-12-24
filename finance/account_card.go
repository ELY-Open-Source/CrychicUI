package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccountCardOptions word the face; Mask takes the last four digits.
type AccountCardOptions struct{ Mask, Holder, Expires, Network string }

var (
	faceBase = s.Of(s.MaxWidth(360), s.MinHeight(200), s.Justify(s.SpaceBetween), s.Gap(12), s.Padding(20))
	faceLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.12)}))
)

// AccountCard is a bank card face with a masked number.
func AccountCard(bank, last4 string, o AccountCardOptions) ui.Element {
	if bank == "" || len(last4) != 4 {
		panic(fmt.Sprintf("finance: AccountCard %q needs four digits, got %q", bank, last4))
	}
	for _, r := range last4 {
		if r < '0' || r > '9' {
			panic(fmt.Sprintf("finance: AccountCard %q needs four digits, got %q", bank, last4))
		}
	}
	def(&o.Mask, "•••• %s")
	root := ui.Column().BaseStyle(faceBase).Style(faceLook, corners()).Role(ui.RoleGroup).Label(bank)
	ease := func(from, to float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: to, Ease: ui.EaseOut}},
			ui.KeyframeOptions{NonMotion: fade})
	}
	// kit.Arrive has no turn.
	root.Style(ui.LivePose(ui.AnimatedPose{Y: ease(12, 0, false), Rotate: ease(-2, 0, false)}), ui.LiveOpacity(ease(0, 1, true)))
	sweep := drawIn(900 * time.Millisecond)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			ring := s.Palette.AccentText.Alpha(0.1)
			big, small := r.H*1.2, r.H*0.7
			p.Fill(ui.Rect{X: r.X + r.W - big*0.6*sweep.Peek(), Y: r.Y - big*0.5, W: big, H: big}, ring, 999)
			p.Fill(ui.Rect{X: r.X + r.W - small*0.8, Y: r.Y + r.H - small*0.5, W: small, H: small}, ring, 999)
		})(p, r)
	})
	repaint(root, sweep.Get)
	return root.Children(func() {
		row(8, func() {
			ui.Text(bank).Style(bold, rest, s.SingleLine(true))
			if o.Network != "" {
				word(o.Network, 0.9).Style(bold, s.Italic(true))
			}
		})
		ui.Box().BaseStyle(s.Size(40, 30)).Style(s.Radius(kit.Space(1.5)), s.BorderWidth(1),
			s.Background(blend(s.Palette.Warning, s.Palette.AccentText, 0.35)), s.BorderColor(s.Palette.AccentText.Alpha(0.35)))
		word(fmt.Sprintf(o.Mask, last4), 1.15).Style(s.Font("monospace"))
		if o.Holder != "" || o.Expires != "" {
			row(8, func() {
				line(o.Holder, 0.8).Style(rest)
				figure(o.Expires, 0.8)
			})
		}
	})
}
