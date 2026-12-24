package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shipping is what a ShippingForm edits; Speed is an ID.
type Shipping struct {
	Address input.Address
	Speed   string
}

// Speed is a delivery option; Detail holds price and days.
type Speed struct{ ID, Name, Detail string }

// ShippingFormOptions tune a ShippingForm.
type ShippingFormOptions struct {
	// Delivery titles the speed cards; Address labels the rows.
	Delivery string
	Address  input.AddressFieldOptions
}

// ShippingForm edits an address and picks a delivery speed card.
func ShippingForm(value *ui.Signal[Shipping], speeds []Speed, o ShippingFormOptions) ui.Element {
	if value == nil || len(speeds) == 0 {
		panic("form: ShippingForm needs a value and speeds")
	}
	kit.Unique(speeds, func(p Speed) string { return p.ID }, "form: ShippingForm")
	def(&o.Delivery, "Delivery")
	root, all := stack(formBase), whole(value)
	return root.Children(func() {
		piece(root, all, func(v *Shipping) *input.Address { return &v.Address }, func(v *ui.Signal[input.Address]) ui.Element {
			return input.AddressField(v, o.Address)
		})
		ui.Text(o.Delivery).Style(s.FontWeight(600))
		for _, p := range speeds {
			piece(root, all, func(v *Shipping) *string { return &v.Speed }, func(v *ui.Signal[string]) ui.Element {
				return choice.OptionCard(p.Name, p.Detail, p.ID, v)
			}).OnChange(func() { kit.Log("ShippingForm", "speed") })
		}
	})
}
