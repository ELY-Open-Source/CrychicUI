package shop

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckoutStep is one checkout stage.
type CheckoutStep uint8

// Checkout stages.
const (
	Cart CheckoutStep = iota
	Shipping
	Payment
	Done
)

// CheckoutStepsOptions name the stages.
type CheckoutStepsOptions struct{ Cart, Shipping, Payment, Done string }

var (
	stepColumn = s.Of(s.Gap(6), s.Align(s.Center), s.Padding(4))
	stepLook   = s.Of(kept, plain, s.Checked(s.Background(s.Palette.SurfaceHover.Alpha(0))))
	dotLook    = s.Of(kept, pill, eased, muted, s.Background(s.Palette.Surface))
	dotLit     = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// CheckoutSteps steps through checkout, done stages checked; cue Tick.
func CheckoutSteps(current *ui.Signal[CheckoutStep], o CheckoutStepsOptions) ui.Element {
	const text = "shop: CheckoutSteps needs a known step"
	if current == nil {
		panic(text)
	}
	def(&o.Cart, "Cart")
	def(&o.Shipping, "Shipping")
	def(&o.Payment, "Payment")
	def(&o.Done, "Done")
	names := [...]string{o.Cart, o.Shipping, o.Payment, o.Done}
	now := valid(current.Get, func(v CheckoutStep) {
		if v > Done {
			panic(text)
		}
	})
	root := ui.Row().Style(filled, s.Align(s.Start)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup)
	return root.Label(func() string { return names[now()] }).Children(func() {
		for i, name := range names {
			step := CheckoutStep(i)
			if i > 0 {
				link(16, s.Palette.Accent, func() bool { return step <= now() })
			}
			on := func() bool { return step == now() }
			b := kit.Press(ui.ButtonBase().BaseStyle(stepColumn).Label(name).Checked(on).Style(stepLook, round()))
			b.OnClick(func() {
				if current.Peek() == step {
					return
				}
				current.Set(step)
				root.SetChanged()
				sound.Play(sound.Tick)
				kit.Log("CheckoutSteps", "step", "value", int(step))
			}).Children(func() {
				stepDot(7, 0.75, 0.25, ui.Snappy, func() bool { return step <= now() }, on).Children(func() {
					ui.Show(func() bool { return step < now() }, func() { glyph("check", 14) }, func() {
						ui.Text(strconv.Itoa(i+1)).Style(size(0.75), bold)
					})
				})
				ui.Text(name).Style(size(0.75), kept, muted, s.When(on, bold, s.TextColor(s.Palette.Text)))
			})
		}
	})
}

// stepDot is a round mark, lit once reached, ringed on.
func stepDot(n, ring, faint float32, a ui.Animation, lit, on func() bool) ui.Element {
	at, wide := ui.AnimateTo(func() float32 { return unit(on()) }, a), kit.Space(ring)
	return tile(n, dotLook, s.BorderColor(s.Palette.Accent.Alpha(faint)), s.When(lit, dotLit),
		s.BorderWidth(func() float32 { return wide() * max(0, at.Get()) }))
}
