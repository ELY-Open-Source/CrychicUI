package display

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CountdownTo is days, hours, minutes and seconds to a time.
func CountdownTo(target time.Time) ui.Element {
	now := ticking(func(now time.Time) time.Duration {
		left := target.Sub(now)
		if left <= 0 {
			return 0
		}
		if part := left % time.Second; part > 0 {
			return part + time.Millisecond
		}
		return time.Second
	})
	return kit.Numeric(func() string {
		d := max(0, target.Sub(now.Get()))
		return fmt.Sprintf("%dd %02dh %02dm %02ds", d/(24*time.Hour), d/time.Hour%24, d/time.Minute%60, d/time.Second%60)
	}).Style(s.FontFeatures("tnum"))
}
