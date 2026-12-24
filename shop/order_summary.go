package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SummaryLine is one order amount; negative ones are discounts.
type SummaryLine struct {
	ID, Label string
	Amount    float64
}

// OrderSummaryOptions word the summary.
type OrderSummaryOptions struct{ Title, Total string }

// OrderSummary shows lines, green discounts and a rolling total.
func OrderSummary[V ui.ListValue[SummaryLine]](lines V, currency string, o OrderSummaryOptions) ui.Element {
	const text = "shop: OrderSummary needs lines and a currency"
	read := kit.List[SummaryLine](lines)
	if read == nil || currency == "" {
		panic(text)
	}
	def(&o.Title, "Order summary")
	def(&o.Total, "Total")
	list := listed(read, func(l SummaryLine) string { return l.ID }, fmt.Sprintf("shop: OrderSummary %q", o.Title), func(all []SummaryLine) {
		if len(all) == 0 {
			panic(text)
		}
		for _, l := range all {
			if l.Label == "" || !finite(l.Amount) {
				panic(fmt.Sprintf("shop: OrderSummary line %q needs a label and a finite amount", l.Label))
			}
		}
	})
	return kit.Card().Style(filled).Role(ui.RoleGroup).Label(o.Title).Children(func() {
		kit.CardHead("receipt", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(_ string, l func() SummaryLine) {
				stagger(ui.Row().Style(filled)).Children(func() {
					ui.Text(func() string { return l().Label }).Style(size(0.85), rest, s.SingleLine(true))
					signedMoney(func() float64 { return l().Amount }, currency).
						Style(size(0.85), s.When(func() bool { return l().Amount < 0 }, s.TextColor(s.Palette.Success)))
				})
			})
		})
		ui.Row().BaseStyle(row, s.Padding(12)).Style(filled, above, s.Background(s.Palette.Surface)).Children(func() {
			ui.Text(o.Total).Style(bold, s.Grow(1))
			signedMoney(func() float64 {
				var v float64
				for _, l := range list.all.Get() {
					v += l.Amount
				}
				return v
			}, currency).Style(bold, size(1.2))
		})
	})
}
