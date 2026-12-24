package shop

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shakeTime is how long a refusal pushes the field.
const shakeTime = 60 * time.Millisecond

// CouponOptions word the coupon field; Applied takes the code.
type CouponOptions struct {
	Placeholder, Apply, Invalid, Applied string
	// OnApply hears each try and whether it was valid.
	OnApply func(valid bool)
}

var couponBase = s.Of(row, s.Gap(8), s.Padding(4, 4, 4, 12))

// Coupon applies a valid code or shakes; cue Success, Error.
func Coupon(code *ui.Signal[string], codes []string, applied *ui.Signal[string], o CouponOptions) ui.Element {
	if code == nil || applied == nil || len(codes) == 0 {
		panic("shop: Coupon needs a code, the valid codes and bound state")
	}
	def(&o.Placeholder, "Coupon code")
	def(&o.Apply, "Apply")
	def(&o.Invalid, "Invalid coupon")
	def(&o.Applied, "%s applied")
	bad := ui.NewSignal(false)
	kick, shake := pulse(shakeTime)
	root := ui.Column().BaseStyle(s.Gap(6)).Style(filled).Role(ui.RoleGroup)
	apply := func() {
		entered, ok := strings.TrimSpace(code.Peek()), false
		for _, one := range codes {
			ok = ok || entered != "" && strings.EqualFold(entered, strings.TrimSpace(one))
		}
		bad.Set(!ok)
		if ok {
			if applied.Peek() != entered {
				applied.Set(entered)
				root.SetChanged()
			}
			sound.Play(sound.Success)
			kit.Log("Coupon", "applied")
		} else {
			shake()
			sound.Play(sound.Error)
			kit.Log("Coupon", "rejected")
		}
		if o.OnApply != nil {
			o.OnApply(ok)
		}
	}
	return root.Children(func() {
		// A brief push sprung back by Bouncy makes the shake.
		push := kit.Space(3)
		x := ui.AnimateTo(func() float32 { return push() * unit(kick.Get()) }, ui.Bouncy)
		ui.Row().BaseStyle(couponBase).Style(filled, round(), edge, eased, s.When(bad, s.BorderColor(s.Palette.Danger)),
			ui.LivePose(ui.AnimatedPose{X: x})).Children(func() {
			glyph("ticket-percent", 16).Style(muted)
			ui.TextInputBase(code).Placeholder(o.Placeholder).OnSubmit(apply).OnChange(func() {
				bad.Set(false)
				root.SetChanged()
			}).Label(o.Placeholder).Style(s.Grow(1))
			b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(5, 12)).Label(o.Apply).Style(kept, round(), solid).
				Disabled(func() bool { return strings.TrimSpace(code.Get()) == "" }))
			b.OnClick(apply).Children(func() { ui.Text(o.Apply).Style(bold, kept) })
		})
		ui.Show(bad, func() {
			couponNote("circle-x", s.Palette.Danger, func() { ui.Text(o.Invalid).Style(size(0.8), s.TextColor(s.Palette.Danger)) })
		})
		ui.Show(func() bool { return !bad.Get() && applied.Get() != "" }, func() {
			couponNote("circle-check", s.Palette.Success, func() {
				ui.Text(func() string { return fmt.Sprintf(o.Applied, applied.Get()) }).Style(size(0.8), bold, s.TextColor(s.Palette.Success))
			})
		})
	})
}

func couponNote(mark string, ink s.Color, text func()) {
	ui.Row().BaseStyle(row, s.Gap(6)).Style(kit.Enter).Children(func() {
		glyph(mark, 12).Style(s.TextColor(ink))
		text()
	})
}
