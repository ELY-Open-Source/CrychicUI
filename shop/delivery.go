package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeliveryOption is one delivery speed; a zero Price reads Free.
type DeliveryOption struct {
	ID, Name, Date string
	Price          float64
}

// DeliveryOptions word free delivery.
type DeliveryOptions struct{ Free string }

var deliveryBase = s.Of(row, s.Gap(12), s.Padding(12))

// Delivery picks a speed from priced radio cards; cue Select.
func Delivery[V ui.ListValue[DeliveryOption]](label string, choices V, currency string, selected *ui.Signal[string], o DeliveryOptions) ui.Element {
	text := fmt.Sprintf("shop: Delivery %q needs choices, a currency and a selection", label)
	read := kit.List[DeliveryOption](choices)
	if label == "" || read == nil || currency == "" || selected == nil {
		panic(text)
	}
	def(&o.Free, "Free")
	id := func(ch DeliveryOption) string { return ch.ID }
	list := listed(read, id, fmt.Sprintf("shop: Delivery %q", label), func(all []DeliveryOption) {
		if !subset([]string{selected.Get()}, column(all, id)) {
			panic(text)
		}
		for i, ch := range all {
			if ch.Name == "" || ch.Date == "" || ch.Price < 0 || !finite(ch.Price) ||
				repeats(all, i, func(ch DeliveryOption) string { return ch.Name }) {
				panic(fmt.Sprintf("shop: Delivery %q choice %q needs a unique name, a date and a price", label, ch.Name))
			}
		}
	})
	root := ui.Column().BaseStyle(s.Gap(8)).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleRadioGroup).Label(label)
	return root.Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, ch func() DeliveryOption) {
			on := func() bool { return selected.Get() == id }
			name := func() string { return ch().Name }
			b := kit.Press(ui.ButtonBase().BaseStyle(deliveryBase).Label(name).Checked(on).Style(filled, round(), option, picked))
			b.OnClick(func() {
				if selected.Peek() == id {
					return
				}
				selected.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Delivery", "selected", "index", list.at(id))
			})
			stagger(b).Children(func() {
				radio(on)
				ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
					ui.Text(name).Style(bold, line)
					ui.Row().BaseStyle(row, s.Gap(4)).Style(muted).Children(func() {
						glyph("truck", 12)
						ui.Text(func() string { return ch().Date }).Style(size(0.75), kept)
					})
				})
				ui.Show(func() bool { return ch().Price == 0 }, func() { kit.Chip(o.Free, s.Palette.Success) }, func() {
					money(func() float64 { return ch().Price }, currency).Style(bold, kept)
				})
			})
		})
	})
}
