package form

import (
	"regexp"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

var expiryPattern = regexp.MustCompile(`^(0[1-9]|1[0-2])/\d\d$`)

// Payment is the value a PaymentForm edits.
type Payment struct{ Number, Expiry, CVC, Name string }

// PaymentFormOptions tune a PaymentForm.
type PaymentFormOptions struct {
	// Name and Pay are labels; the rest tune card fields.
	Name, Pay string
	Card      input.CardNumberFieldOptions
	Expiry    input.ExpiryFieldOptions
	CVC       input.CVCFieldOptions
}

// PaymentForm takes card, expiry, CVC and name, then pays.
func PaymentForm(value *ui.Signal[Payment], onPay func(), o PaymentFormOptions) ui.Element {
	if value == nil {
		panic("form: PaymentForm needs a value")
	}
	needs("PaymentForm", "onPay", onPay)
	def(&o.Name, "Name on card")
	def(&o.Pay, "Pay")
	root, all := stack(formBase), whole(value)
	return root.Children(func() {
		piece(root, all, func(v *Payment) *string { return &v.Number }, func(v *ui.Signal[string]) ui.Element {
			return input.CardNumberField(v, o.Card)
		})
		FormRow([]func(){
			func() {
				piece(root, all, func(v *Payment) *string { return &v.Expiry }, func(v *ui.Signal[string]) ui.Element {
					return input.ExpiryField(v, o.Expiry)
				})
			},
			func() {
				piece(root, all, func(v *Payment) *string { return &v.CVC }, func(v *ui.Signal[string]) ui.Element {
					return input.CVCField(v, o.CVC)
				})
			},
		})
		var name ui.Element
		FieldGroup(o.Name, FieldGroupOptions{}, func() {
			name = piece(root, all, func(v *Payment) *string { return &v.Name }, textField)
		})
		submits(o.Pay, sound.Success, name, func() bool { return payable(value.Get()) }, func() {
			kit.Log("PaymentForm", "pay")
			onPay()
		})
	})
}

// payable reports whether every card field is complete.
func payable(v Payment) bool {
	n, cvc := digits(v.Number), digits(v.CVC)
	return len(n) >= 13 && len(n) <= 19 && expiryPattern.MatchString(v.Expiry) && len(cvc) >= 3 && len(cvc) <= 4 &&
		len(cvc) == len(v.CVC) && !blank(v.Name)
}

// digits keeps the ASCII digits of s.
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
