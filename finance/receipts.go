package finance

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Receipt is one scanned receipt; Items counts its lines.
type Receipt struct {
	ID, Merchant, Date string
	Items              int
	Amount             float64
}

// ReceiptsOptions word the card; Item and Items take counts.
type ReceiptsOptions struct{ Title, Total, Item, Items, Empty string }

// Receipts lists scanned receipts and their total.
func Receipts[V ui.ListValue[Receipt]](receipts V, currency string, o ReceiptsOptions) ui.Element {
	if currency == "" {
		panic("finance: Receipts needs a currency")
	}
	if kit.IsNil(receipts) {
		panic("finance: Receipts requires non-nil receipts")
	}
	def(&o.Title, "Receipts")
	list := listed(receipts, func(r Receipt) string { return r.ID }, fmt.Sprintf("finance: Receipts %q", o.Title), func(all []Receipt) {
		for _, r := range all {
			if r.Merchant == "" || r.Date == "" || r.Items < 0 || r.Amount < 0 || !finite(r.Amount) {
				panic(fmt.Sprintf("finance: Receipts receipt %q needs a date and amounts of zero or more", r.Merchant))
			}
		}
	})
	sum := checked(func() float64 {
		v := list.sum(func(r Receipt) float64 { return r.Amount })
		if !finite(v) {
			panic("finance: Receipts total overflow")
		}
		return v
	})
	def(&o.Total, "Total")
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	def(&o.Empty, "No receipts scanned")
	return card(8).Children(func() {
		kit.CardHead("scan-line", o.Title, func() {
			kit.Chip(func() string { return strconv.Itoa(list.count()) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(s.Padding(4, 12)).Style(filled).Children(func() {
			ui.Show(func() bool { return list.count() == 0 }, func() {
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(6), s.Padding(20)).Style(filled, kit.Enter).Children(func() {
					glyph("receipt", 22).Style(muted)
					ui.Text(o.Empty).Style(muted, rem(0.85))
				})
			})
			arrive := kit.Stagger()
			list.each(func(_ string, receipt func() Receipt, at func() int) {
				arrive(entry(list.notLast(at))).Children(func() {
					ui.Box().BaseStyle(centered, s.Size(32, 40)).
						Style(kept, s.Radius(kit.Space(1)), surface, outlined, s.TextColor(hue(at))).
						Children(func() { glyph("receipt-text", 16) })
					stack(2, func() {
						line(func() string { return receipt().Merchant }, 0.85).Style(bold, filled)
						line(func() string {
							r := receipt()
							switch {
							case r.Items == 1:
								return r.Date + " · " + fmt.Sprintf(o.Item, r.Items)
							case r.Items > 1:
								return r.Date + " · " + fmt.Sprintf(o.Items, r.Items)
							}
							return r.Date
						}, 0.75).Style(muted, filled)
					})
					money(func() float64 { return receipt().Amount }, currency, 0.85).Style(bold, kept)
				})
			})
		})
		total(o.Total, sum.Get, currency)
	})
}
