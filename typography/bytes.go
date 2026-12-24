package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

var byteUnits = [...]string{"B", "KB", "MB", "GB", "TB"}

// Bytes is a human byte size with rolling digits.
func Bytes(n func() int64) ui.Element {
	need("Bytes", "", "n", n)
	locale := formatLocale()
	return kit.Numeric(func() string {
		count := n()
		if count < 0 {
			panic("typography: Bytes count must be non-negative")
		}
		value, unit := float64(count), 0
		for value >= 1000 && unit < len(byteUnits)-1 {
			value /= 1000
			unit++
		}
		o := i18n.NumberOptions{MaxFractionDigits: 1, Integer: unit == 0}
		return i18n.FormatNumber(locale(), value, o) + " " + byteUnits[unit]
	})
}
