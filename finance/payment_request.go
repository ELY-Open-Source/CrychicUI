package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaymentRequestOptions word the request; Requests takes the payer.
type PaymentRequestOptions struct{ Pay, Paid, Requests, Note string }

// PaymentRequest shows who asks for how much; cue Success.
func PaymentRequest[V ui.FloatValue](amount V, payer, currency string, paid *ui.Signal[bool], o PaymentRequestOptions) ui.Element {
	read := num(amount)
	owed := checked(func() float64 {
		v := read()
		if v <= 0 || !finite(v) || payer == "" || currency == "" || paid == nil {
			panic(fmt.Sprintf("finance: PaymentRequest from %q needs a positive amount, a currency and bound state", payer))
		}
		return v
	})
	def(&o.Pay, "Pay")
	def(&o.Paid, "Paid")
	def(&o.Requests, "%s requests")
	root := card(8, stackBase)
	return root.Children(func() {
		row(10, func() {
			display.Avatar(payer, nil).Style(kept)
			stack(2, func() {
				line(fmt.Sprintf(o.Requests, payer), 0.9).Style(bold, filled)
				if o.Note != "" {
					ui.Text(o.Note).Style(muted, rem(0.8), filled)
				}
			})
		})
		money(owed.Get, currency, 2).Style(bold)
		settleButton(pick(paid.Get, o.Paid, o.Pay), 6, paid.Get, paid.Get).OnClick(func() {
			if paid.Peek() {
				return
			}
			paid.Set(true)
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("PaymentRequest", "paid")
		}).Children(func() {
			glyph(pick(paid.Get, "circle-check", "send-horizontal"), 16).ContentTransition(fading)
			ui.Text(pick(paid.Get, o.Paid, o.Pay)).Style(bold, kept).ContentTransition(fading)
		})
	})
}

// settleButton is a wide accent button, green once done.
func settleButton(name func() string, gap float32, done, off func() bool) ui.Element {
	return kit.Press(ui.ButtonBase().BaseStyle(across, centered, s.Gap(gap), s.Padding(10, 12)).
		Style(filled, corners(), s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
			s.Hover(s.Background(s.Palette.AccentHover)),
			s.When(done, s.Background(s.Palette.Success)))).
		Label(name).Disabled(off)
}
