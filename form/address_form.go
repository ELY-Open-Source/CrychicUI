package form

import (
	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// AddressFormOptions tune an AddressForm.
type AddressFormOptions struct {
	// Country labels the select; Address labels the rows.
	Country string
	Address input.AddressFieldOptions
}

// AddressForm edits a country and a street address.
func AddressForm(value *ui.Signal[input.Address], country *ui.Signal[string], countries []string, o AddressFormOptions) ui.Element {
	if value == nil || country == nil {
		panic("form: AddressForm needs an address and a country")
	}
	def(&o.Country, "Country")
	root := stack(formBase)
	return root.Children(func() {
		FieldGroup(o.Country, FieldGroupOptions{}, func() {
			edited(root, choice.Dropdown(o.Country, countries, country)).
				OnChange(func() { kit.Log("AddressForm", "country") })
		})
		edited(root, input.AddressField(value, o.Address))
	})
}
