package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReceiptOptions word the slip; Meta sits under the number.
type ReceiptOptions struct{ Title, Total, Each, Meta string }

// Receipt is an itemized slip with dashed rules and total.
func Receipt[V ui.ListValue[CartItem]](number string, items V, currency string, o ReceiptOptions) ui.Element {
	text := fmt.Sprintf("shop: Receipt %q needs items and a currency", number)
	read := kit.List[CartItem](items)
	if number == "" || read == nil || currency == "" {
		panic(text)
	}
	def(&o.Title, "Receipt")
	def(&o.Total, "Total")
	def(&o.Each, "%d × %s")
	list := listed(read, cartID, fmt.Sprintf("shop: Receipt %q", number), func(all []CartItem) {
		if len(all) == 0 {
			panic(text)
		}
		for _, it := range all {
			validProduct("Receipt", it.Product)
			if it.Quantity <= 0 {
				panic(fmt.Sprintf("shop: Receipt %q line %q needs a quantity", number, it.Product.Name))
			}
		}
	})
	price := moneyText(currency)
	rule := func() { ui.Box().Style(filled, s.Height(0), above, s.BorderStyle(s.Dashed)) }
	return card(12, s.Gap(12), s.Padding(16)).Role(ui.RoleGroup).Children(func() {
		ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center)).Style(filled).Children(func() {
			tile(10, pill, s.Background(s.Palette.Surface), muted).Children(func() { glyph("receipt", 18) })
			ui.Text(o.Title).Style(bold, kept)
			kit.Numeric(number).Style(size(0.8), muted, kept)
			if o.Meta != "" {
				kit.Muted(o.Meta).Style(size(0.75), s.TextAlign(s.Center))
			}
		})
		rule()
		ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(_ string, it func() CartItem) {
				stagger(ui.Row().BaseStyle(topRow, s.Gap(8)).Style(filled)).Children(func() {
					ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
						ui.Text(func() string { return it().Product.Name }).Style(size(0.85), filled)
						kit.Muted(func() string { return fmt.Sprintf(o.Each, it().Quantity, price(it().Product.Price)) }).Style(size(0.75))
					})
					money(func() float64 { return it().sum() }, currency).Style(size(0.85), kept)
				})
			})
		})
		rule()
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			ui.Text(o.Total).Style(bold, rest)
			money(func() float64 { return total(list.all.Get()) }, currency).Style(bold, size(1.15), kept)
		})
	})
}
