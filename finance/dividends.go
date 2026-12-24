package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dividend is one dividend payment; Name is optional.
type Dividend struct {
	ID, Symbol, Name, Date string
	Amount                 float64
}

// DividendsOptions word the card.
type DividendsOptions struct{ Title string }

// Dividends lists payments by date under their total.
func Dividends[V ui.ListValue[Dividend]](payments V, currency string, o DividendsOptions) ui.Element {
	def(&o.Title, "Dividends")
	list := listed(payments, func(d Dividend) string { return d.ID }, fmt.Sprintf("finance: Dividends %q", o.Title), func(all []Dividend) {
		if len(all) == 0 || currency == "" {
			panic("finance: Dividends needs payments and a currency")
		}
		for _, d := range all {
			if d.Symbol == "" || d.Date == "" || d.Amount < 0 || !finite(d.Amount) {
				panic(fmt.Sprintf("finance: Dividends payment %q needs a date and an amount of zero or more", d.Symbol))
			}
		}
	})
	sum := checked(func() float64 {
		v := list.sum(func(d Dividend) float64 { return d.Amount })
		if !finite(v) {
			panic("finance: Dividends total overflows")
		}
		return v
	})
	green := s.TextColor(s.Palette.Success)
	return card(8).Children(func() {
		kit.CardHead("coins", o.Title, func() { money(sum.Get, currency, 1).Style(bold, green, kept) })
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, payment func() Dividend, at func() int) {
				arrive(entry(list.notLast(at))).Children(func() {
					symbolTile(func() string { return payment().Symbol })
					stack(2, func() {
						line(func() string {
							d := payment()
							if d.Name != "" {
								return d.Symbol + " · " + d.Name
							}
							return d.Symbol
						}, 0.85).Style(bold, filled)
						dated(func() string { return payment().Date })
					})
					ui.Row().Style(kept, green).Children(func() {
						word("+", 0.85).Style(bold)
						money(func() float64 { return payment().Amount }, currency, 0.85).Style(bold, kept)
					})
				})
			})
		})
	})
}

// dated is muted text after a small calendar.
func dated(text func() string) {
	ui.Row().BaseStyle(across, s.Gap(4)).Style(muted).Children(func() {
		glyph("calendar", 12)
		word(text, 0.75)
	})
}
