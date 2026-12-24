package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveClock is the current time with seconds ticking.
func LiveClock() ui.Element {
	c := ui.Current()
	now := ticking(func(now time.Time) time.Duration { return time.Second - time.Duration(now.Nanosecond()) })
	return kit.Numeric(func() string {
		return i18n.FormatDate(c.Region().Get().FormatLocale(c.Locale()), now.Get(), i18n.DateOptions{Time: i18n.MediumStyle})
	}).Style(s.FontFeatures("tnum"))
}
