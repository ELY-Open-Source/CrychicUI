package input

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Address is the value an AddressField edits.
type Address struct{ Street, City, Region, Postal string }

// AddressFieldOptions tune an AddressField.
type AddressFieldOptions struct {
	// Street, City, Region and Postal are row labels.
	Street, City, Region, Postal string
}

// AddressField edits street, city, region and postal code.
func AddressField(value *ui.Signal[Address], o AddressFieldOptions) ui.Element {
	if value == nil {
		panic("input: AddressField needs a value")
	}
	def(&o.Street, "Street")
	def(&o.City, "City")
	def(&o.Region, "Region")
	def(&o.Postal, "Postal code")
	rows := []struct {
		label string
		of    func(a *Address) *string
	}{
		{o.Street, func(a *Address) *string { return &a.Street }},
		{o.City, func(a *Address) *string { return &a.City }},
		{o.Region, func(a *Address) *string { return &a.Region }},
		{o.Postal, func(a *Address) *string { return &a.Postal }},
	}
	root := stack(8)
	return root.Children(func() {
		for i, row := range rows {
			line := ui.Box().BaseStyle(across, s.Gap(8)).Style(filled)
			kit.Arrive(line, kit.From{Fade: 1}, time.Duration(i)*40*time.Millisecond).Children(func() {
				name := kit.Muted(row.label).Style(s.Width(kit.Rem(6)), s.NoShrink(true))
				whole := func() string {
					a := value.Get()
					return *row.of(&a)
				}
				text := part(whole)
				in := themed(text, row.label)
				in.LabelledBy(name).Style(s.Grow(1))
				forwardPart(root, in.Element, text, whole, func() {
					a := value.Peek()
					*row.of(&a) = text.Peek()
					value.Set(a)
				})
			})
		}
	})
}
