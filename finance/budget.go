package finance

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BudgetItem is one category budget.
type BudgetItem struct {
	ID, Category string
	Used, Limit  float64
}

// BudgetOptions word the card; Of takes used and limit.
type BudgetOptions struct{ Title, Left, Over, Of string }

// Budget shows category budgets with bars warming as they fill.
func Budget[V ui.ListValue[BudgetItem]](rows V, currency string, o BudgetOptions) ui.Element {
	def(&o.Title, "Budgets")
	list := listed(rows, func(b BudgetItem) string { return b.ID }, fmt.Sprintf("finance: Budget %q", o.Title), func(all []BudgetItem) {
		if len(all) == 0 || currency == "" {
			panic("finance: Budget needs rows and a currency")
		}
		for _, b := range all {
			if b.Category == "" || b.Used < 0 || b.Limit <= 0 || !finite(b.Used) || !finite(b.Limit) {
				panic(fmt.Sprintf("finance: Budget row %q needs used of zero or more and a positive limit", b.Category))
			}
		}
	})
	def(&o.Left, "%s left")
	def(&o.Over, "%s over")
	def(&o.Of, "%s of %s")
	text := moneyText(currency)
	return card(8).Children(func() {
		kit.CardHead("piggy-bank", o.Title, nil)
		ui.Column().BaseStyle(s.Gap(14), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(_ string, item func() BudgetItem, _ func() int) {
				used := func() float64 { return item().Used / item().Limit }
				over := func() bool { return used() > 1 }
				category := func() string { return item().Category }
				arrive(ui.Column().BaseStyle(s.Gap(6)).Style(filled)).Children(func() {
					row(8, func() {
						stack(1, func() {
							line(category, 0.85).Style(bold, filled)
							line(func() string { return fmt.Sprintf(o.Of, text(item().Used), text(item().Limit)) }, 0.75).Style(muted, filled)
						})
						kit.Chip(func() string {
							return fmt.Sprintf(pick(over, o.Over, o.Left)(), text(math.Abs(item().Limit-item().Used)))
						}, pick(over, s.Palette.Danger, s.Palette.Success))
					})
					level(category, used, func() s.Color {
						switch v := used(); {
						case v > 1:
							return s.Palette.Danger
						case v >= 0.8:
							return s.Palette.Warning
						}
						return s.Palette.Accent
					}, 2)
				})
			})
		})
	})
}
