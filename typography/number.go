package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Number is localized text with rolling digits.
func Number[V ui.FloatValue](value V) ui.Element {
	need("Number", "", "value", value)
	read, locale := num(value), formatLocale()
	return kit.Numeric(func() string {
		v := read()
		if !finiteNumber(v) {
			panic("typography: Number value must be finite")
		}
		return i18n.FormatNumber(locale(), v, i18n.NumberOptions{})
	})
}
