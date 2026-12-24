package finance

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PnLOptions word the card; a positive Basis adds percent.
type PnLOptions struct {
	Label, Period string
	Basis         float64
}

// PnL shows profit and loss in sign color; rolls.
func PnL[V ui.FloatValue](value V, currency string, o PnLOptions) ui.Element {
	read := num(value)
	now := checked(func() (v struct{ value, percent float64 }) {
		v.value = read()
		if !finite(v.value) || currency == "" || o.Basis < 0 || !finite(o.Basis) {
			panic("finance: PnL needs a finite value, a currency and a basis of zero or more")
		}
		if o.Basis > 0 {
			v.percent = 100 * (v.value / o.Basis)
			if !finite(v.percent) {
				panic("finance: PnL change overflows")
			}
		}
		return v
	})
	def(&o.Label, "Profit and loss")
	amount := func() float64 { return now.Get().value }
	ink := func() s.Color { return changeInk(amount()) }
	return card(8, stackBase).Children(func() {
		row(12, func() {
			tile(pick(func() bool { return amount() < 0 }, "trending-down", "trending-up"), ink, 10)
			line(o.Label, 0.85).Style(muted, rest)
			if o.Period != "" {
				kit.Chip(o.Period, s.Palette.TextMuted)
			}
		})
		row(8, func() {
			ui.Row().Style(rest, eased, s.TextColor(ink)).Children(func() {
				word(pick(func() bool { return amount() > 0 }, "+", ""), 1.8).Style(bold)
				money(amount, currency, 1.8).Style(bold, kept)
			})
			if o.Basis > 0 {
				changePill(func() float64 { return now.Get().percent })
			}
		})
	})
}
