package typography

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Timestamp is localized date and time with a full tooltip.
func Timestamp(when func() time.Time) ui.Element {
	need("Timestamp", "", "when", when)
	locale := formatLocale()
	show := func(date, clock i18n.Style) func() string {
		return func() string { return i18n.FormatDate(locale(), when(), i18n.DateOptions{Date: date, Time: clock}) }
	}
	return crossFade(ui.Text(show(i18n.MediumStyle, i18n.ShortStyle))).Tooltip(show(i18n.FullStyle, i18n.LongStyle))
}
