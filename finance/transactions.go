package finance

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Transaction is one merchant transaction; When and Icon are optional.
type Transaction struct {
	ID, Merchant, Category string
	Amount                 float64
	When, Icon             string
}

func txID(tx Transaction) string { return tx.ID }

// TransactionsOptions word the card and its empty state.
type TransactionsOptions struct{ Title, Empty string }

// dayLine is a row's ID, or the heading above it.
type dayLine struct{ day, id string }

// Transactions lists rows under day headings, income in green.
func Transactions[V ui.ListValue[Transaction]](rows V, currency string, o TransactionsOptions) ui.Element {
	if currency == "" {
		panic("finance: Transactions needs a currency")
	}
	if kit.IsNil(rows) {
		panic("finance: Transactions requires non-nil rows")
	}
	def(&o.Title, "Transactions")
	def(&o.Empty, "No transactions yet")
	list := listed(rows, txID, fmt.Sprintf("finance: Transactions %q", o.Title), func(all []Transaction) {
		for _, tx := range all {
			checkTx(tx, currency)
		}
	})
	return card(8).Children(func() {
		kit.CardHead("receipt", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(list.count()) }, s.Palette.TextMuted)
		})
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			ui.Show(func() bool { return list.count() == 0 }, func() {
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(8), s.Padding(24, 0)).Style(filled, muted).Children(func() {
					glyph("receipt", 24)
					word(o.Empty, 0.85)
				})
			})
			arrive := kit.Stagger()
			ui.For(func() []dayLine {
				var lines []dayLine
				day := ""
				for _, tx := range list.all.Get() {
					if tx.When != "" && tx.When != day {
						day = tx.When
						lines = append(lines, dayLine{day, tx.ID})
					}
					lines = append(lines, dayLine{id: tx.ID})
				}
				return lines
			}, func(l dayLine) dayLine { return l }, func(l dayLine) {
				if l.day != "" {
					ui.Text(strings.ToUpper(l.day)).BaseStyle(s.Padding(8, 0, 2, 0)).Style(rem(0.7), muted, bold)
					return
				}
				tx, _ := list.follow(l.id)
				arrive(txRow(func() Transaction {
					it := tx()
					it.When = ""
					return it
				}, currency))
			})
		})
	})
}
