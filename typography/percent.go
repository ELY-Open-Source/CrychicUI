package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Percent is localized percent text with sign coloring.
func Percent[V ui.FloatValue](value V) ui.Element {
	need("Percent", "", "value", value)
	read, locale := num(value), formatLocale()
	return kit.Numeric(func() string {
		v := read()
		if !finiteNumber(v) {
			panic("typography: Percent value must be finite")
		}
		return i18n.FormatNumber(locale(), v, i18n.NumberOptions{Percent: true})
	}).Style(s.TextColor(func() s.Color {
		switch v := read(); {
		case v > 0:
			return s.Palette.Success
		case v < 0:
			return s.Palette.Danger
		}
		return s.Palette.Text
	}))
}
