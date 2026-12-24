package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransactionRow shows one transaction; it fades in.
func TransactionRow(tx Transaction, currency string) ui.Element {
	return kit.Arrive(txRow(always(tx), currency), kit.From{Y: 4, Fade: 1}, 0)
}

// checkTx panics on a transaction no row can show.
func checkTx(tx Transaction, currency string) {
	if tx.Merchant == "" || tx.Category == "" || !finite(tx.Amount) || currency == "" {
		panic(fmt.Sprintf("finance: TransactionRow %q needs a category, a finite amount and a currency", tx.Merchant))
	}
}

// txRow builds a transaction row without its arrival.
func txRow(read func() Transaction, currency string) ui.Element {
	now := checked(func() Transaction {
		tx := read()
		checkTx(tx, currency)
		return tx
	})
	in := func() bool { return now.Get().Amount > 0 }
	tint := hue(func() int { return len(now.Get().Category) + int(now.Get().Category[0]) })
	return ui.Row().BaseStyle(entryBase).Style(filled).Children(func() {
		tile(func() string {
			switch mark := now.Get().Icon; {
			case mark != "":
				return mark
			case in():
				return "arrow-down-left"
			}
			return "shopping-bag"
		}, func() s.Color {
			if in() {
				return s.Palette.Success
			}
			return tint()
		}, 10)
		stack(2, func() {
			line(func() string { return now.Get().Merchant }, 0.9).Style(bold, filled)
			line(func() string {
				if tx := now.Get(); tx.When != "" {
					return tx.Category + " · " + tx.When
				}
				return now.Get().Category
			}, 0.75).Style(muted, filled)
		})
		money(func() float64 { return now.Get().Amount }, currency, 1).Style(bold, kept, s.When(in, s.TextColor(s.Palette.Success)))
	})
}
