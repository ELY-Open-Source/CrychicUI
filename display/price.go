package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// amounts are a price now and before.
type amounts struct{ current, old float64 }

// Price shows a current price and an old struck price.
func Price[C, O ui.FloatValue](current C, old O, currency string) ui.Element {
	who := named("Price", currency)
	now, before := number(current, who, "current"), number(old, who, "old")
	both := checked(func() amounts { return amounts{now(), before()} }, func(a amounts) bool {
		return currency != "" && finite(a.current) && finite(a.old) && a.current >= 0 && a.old >= a.current
	}, "display: Price needs nonnegative values and an old price")
	amount := func(value func() float64) func() string {
		shown := formatMoney(value)
		return func() string { return currency + " " + shown() }
	}
	return ui.Box().BaseStyle(valueBase).Children(func() {
		kit.Numeric(amount(func() float64 { return both.Get().current })).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.25)))
		kit.Muted(amount(func() float64 { return both.Get().old })).Style(s.Strikethrough(true)).
			Hidden(func() bool { return both.Get().old == both.Get().current })
	})
}
