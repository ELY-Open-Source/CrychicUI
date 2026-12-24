package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

const badMoney = "typography: Money needs a finite amount and currency"

// Money shows a currency code and two decimals.
func Money[V ui.FloatValue, C ui.StringValue](amount V, currency C) ui.Element {
	need("Money", "", "currency", currency)
	need("Money", currency, "amount", amount)
	read, code, locale := num(amount), str(currency), formatLocale()
	if ui.Untrack(code) == "" {
		panic(badMoney)
	}
	return kit.Numeric(func() string {
		v := read()
		if !finiteNumber(v) {
			panic(badMoney)
		}
		return code() + " " + i18n.FormatNumber(locale(), v, i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2})
	})
}
