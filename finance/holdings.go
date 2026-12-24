package finance

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Holding is one market position; Name is optional.
type Holding struct {
	ID, Symbol, Name string
	Shares, Price    float64
	Change           float64
}

// HoldingsOptions word the card; Shares takes the share count.
type HoldingsOptions struct{ Title, Shares string }

// Holdings lists positions with value and change under a total.
func Holdings[V ui.ListValue[Holding]](positions V, currency string, o HoldingsOptions) ui.Element {
	def(&o.Title, "Holdings")
	list := listed(positions, func(h Holding) string { return h.ID }, fmt.Sprintf("finance: Holdings %q", o.Title), func(all []Holding) {
		if len(all) == 0 || currency == "" {
			panic("finance: Holdings needs positions and a currency")
		}
		for _, p := range all {
			if p.Symbol == "" || p.Shares < 0 || p.Price < 0 || !finite(p.Shares) || !finite(p.Price) || !finite(p.Change) {
				panic(fmt.Sprintf("finance: Holdings position %q needs finite shares, price and change", p.Symbol))
			}
		}
	})
	sum := checked(func() float64 {
		v := list.sum(func(p Holding) float64 { return p.Shares * p.Price })
		if !finite(v) {
			panic("finance: Holdings total overflows")
		}
		return v
	})
	def(&o.Shares, "%s shares")
	return card(8).Children(func() {
		kit.CardHead("briefcase", o.Title, func() { money(sum.Get, currency, 1).Style(bold, kept) })
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, held func() Holding, at func() int) {
				arrive(entry(list.notLast(at))).Children(func() {
					symbolTile(func() string { return held().Symbol })
					stack(2, func() {
						line(func() string { return held().Symbol }, 0.9).Style(bold, filled)
						line(func() string {
							meta := fmt.Sprintf(o.Shares, strconv.FormatFloat(held().Shares, 'f', -1, 64))
							if name := held().Name; name != "" {
								return name + " · " + meta
							}
							return meta
						}, 0.75).Style(muted, filled)
					})
					ui.Column().BaseStyle(s.Align(s.End), s.Gap(4)).Style(kept).Children(func() {
						money(func() float64 { return held().Shares * held().Price }, currency, 0.9).Style(bold)
						changePill(func() float64 { return held().Change })
					})
				})
			})
		})
	})
}
