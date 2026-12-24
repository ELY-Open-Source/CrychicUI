package shop

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GiftCardOptions word the face; Code shows only its last four.
type GiftCardOptions struct{ Title, From, Code string }

var (
	giftBase = s.Of(s.MinHeight(200), s.Justify(s.SpaceBetween), s.Gap(12), s.Padding(16))
	giftLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.12)}))
)

// GiftCard is a card face: amount, message, sender, code.
func GiftCard[A ui.FloatValue, M ui.StringValue](amount A, currency string, message M, o GiftCardOptions) ui.Element {
	const text = "shop: GiftCard needs an amount, a currency and a message, got %v"
	read, words := num(amount), str(message)
	if read == nil || words == nil || currency == "" {
		panic(fmt.Sprintf(text, any(amount)))
	}
	def(&o.Title, "Gift card")
	worth := valid(read, func(v float64) {
		if v < 0 || !finite(v) || words() == "" {
			panic(fmt.Sprintf(text, v))
		}
	})
	root := ui.Column().BaseStyle(giftBase).Style(giftLook, round(), deals()).Role(ui.RoleGroup)
	glow := ui.Keyframes([]ui.Keyframe{{}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		kit.Inside(p.Theme().Radius, func(p *ui.Painter, r ui.Rect) {
			ring := s.Palette.AccentText.Alpha(0.1)
			big, small := r.H*1.1, r.H*0.6
			p.Fill(ui.Rect{X: r.X + r.W - big*0.55*glow.Peek(), Y: r.Y - big*0.45, W: big, H: big}, ring, 999)
			p.Fill(ui.Rect{X: r.X + r.W - small*0.9, Y: r.Y + r.H - small*0.55, W: small, H: small}, ring, 999)
		})(p, r)
	})
	repaint(root, glow.Get)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			glyph("gift", 18)
			ui.Text(o.Title).Style(bold, size(0.85), rest, s.SingleLine(true))
		})
		ui.Column().BaseStyle(s.Gap(4)).Style(filled).Children(func() {
			money(worth, currency).Style(bold, size(1.8))
			ui.Text(message).Style(size(0.9), filled)
		})
		if o.From != "" || o.Code != "" {
			ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
				ui.Text(o.From).Style(size(0.8), s.TextColor(s.Palette.AccentText.Alpha(0.85)), rest, s.SingleLine(true))
				if n := utf8.RuneCountInString(o.Code); n > 0 {
					kit.Numeric("•••• "+string([]rune(o.Code)[max(0, n-4):])).Style(size(0.8), bold, kept)
				}
			})
		}
	})
}

// deals turns, grows and fades a card in.
func deals() s.Attr {
	to := func(from, rest float32, fade bool) *ui.Animated {
		return ui.Keyframes([]ui.Keyframe{{Value: from}, {At: 200 * time.Millisecond, Value: rest, Ease: ui.EaseOut}}, ui.KeyframeOptions{NonMotion: fade})
	}
	return s.Of(ui.LivePose(ui.AnimatedPose{Rotate: to(-3, 0, false), Scale: to(0.94, 1, false)}), ui.LiveOpacity(to(0, 1, true)))
}
