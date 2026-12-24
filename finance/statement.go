package finance

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatementOptions word the card.
type StatementOptions struct{ In, Out, Total string }

// Statement shows a month's rows, money in and out, net.
func Statement[V ui.ListValue[Transaction]](month string, rows V, currency string, o StatementOptions) ui.Element {
	list := listed(rows, txID, fmt.Sprintf("finance: Statement %q", month), func(all []Transaction) {
		if month == "" || len(all) == 0 || currency == "" {
			panic("finance: Statement needs a month, rows and a currency")
		}
		for _, r := range all {
			if !finite(r.Amount) {
				panic("finance: Statement row amount must be finite")
			}
			checkTx(r, currency)
		}
	})
	def(&o.In, "Money in")
	def(&o.Out, "Money out")
	def(&o.Total, "Total")
	sums := checked(func() (v struct{ in, out float64 }) {
		for _, r := range list.all.Get() {
			if r.Amount > 0 {
				v.in += r.Amount
			} else {
				v.out -= r.Amount
			}
		}
		if !finite(v.in) || !finite(v.out) || !finite(v.in-v.out) {
			panic("finance: Statement total overflow")
		}
		return v
	})
	net := func() float64 { return sums.Get().in - sums.Get().out }
	text := moneyText(currency)
	return card(8).Children(func() {
		kit.CardHead("file-text", month, func() {
			kit.Chip(func() string { return strconv.Itoa(list.count()) }, s.Palette.TextMuted)
		})
		ui.Row().BaseStyle(across, s.Gap(8), s.Padding(12, 12, 0, 12)).Style(filled).Children(func() {
			fact(o.In, func() string { return text(sums.Get().in) })
			fact(o.Out, func() string { return text(sums.Get().out) })
		})
		ui.Column().BaseStyle(s.Padding(4, 12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, tx func() Transaction, _ func() int) { arrive(txRow(tx, currency)) })
		})
		total(o.Total, net, currency).Style(s.TextColor(func() s.Color { return changeInk(net()) }))
	})
}
