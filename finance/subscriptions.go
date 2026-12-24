package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Subscription is one recurring charge; Plan and Icon are optional.
type Subscription struct {
	ID, Name, Next string
	Amount         float64
	Plan, Icon     string
}

// SubscriptionsOptions word the card; Renews takes the next date.
type SubscriptionsOptions struct{ Title, Renews string }

// Subscriptions lists recurring charges with their next renewal.
func Subscriptions[V ui.ListValue[Subscription]](rows V, currency string, o SubscriptionsOptions) ui.Element {
	def(&o.Title, "Subscriptions")
	list := listed(rows, func(r Subscription) string { return r.ID }, fmt.Sprintf("finance: Subscriptions %q", o.Title), func(all []Subscription) {
		if len(all) == 0 || currency == "" {
			panic("finance: Subscriptions needs rows and a currency")
		}
		for _, r := range all {
			if r.Name == "" || r.Next == "" || r.Amount < 0 || !finite(r.Amount) {
				panic(fmt.Sprintf("finance: Subscriptions row %q needs a next date and an amount of zero or more", r.Name))
			}
		}
	})
	def(&o.Renews, "Renews %s")
	return card(8).Children(func() {
		kit.CardHead("repeat", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(list.count()) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, item func() Subscription, at func() int) {
				arrive(entry(list.notLast(at))).Children(func() {
					tile(func() string {
						if mark := item().Icon; mark != "" {
							return mark
						}
						return "repeat"
					}, hue(at), 10)
					stack(2, func() {
						line(func() string { return item().Name }, 0.9).Style(bold, filled)
						line(func() string {
							meta := fmt.Sprintf(o.Renews, item().Next)
							if plan := item().Plan; plan != "" {
								return plan + " · " + meta
							}
							return meta
						}, 0.75).Style(muted, filled)
					})
					money(func() float64 { return item().Amount }, currency, 0.85).Style(bold, kept)
				})
			})
		})
	})
}
