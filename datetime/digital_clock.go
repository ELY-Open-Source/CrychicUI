package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DigitalClockOptions tune a DigitalClock.
type DigitalClockOptions struct {
	// Location is the zone shown; local time when nil.
	Location *time.Location
	// Seconds adds a seconds field.
	Seconds bool
}

// DigitalClock rolls its digits; the colon blinks each second.
func DigitalClock(o DigitalClockOptions) ui.Element {
	if o.Location == nil {
		o.Location = time.Local
	}
	c, where, tick := ui.Current(), regional(), every(time.Second)
	now := func() time.Time { return tick().In(o.Location) }
	skeleton := "jm"
	if o.Seconds {
		skeleton = "jms"
	}
	lit := ui.AnimateTo(func() float32 { return unit(c.Preferences().ReduceMotion || now().Second()%2 == 0) }, ui.Smooth)
	digits := func(value func() int) { kit.Numeric(func() string { return fmt.Sprintf("%02d", value()) }) }
	return ui.Row().Style(start, s.FontSize(kit.Rem(2)), s.FontWeight(600)).Role(ui.RoleText).
		Label(func() string { return where().write(now(), skeleton) }).Children(func() {
		digits(func() int {
			hour := now().Hour()
			if where().twelve {
				hour = (hour+11)%12 + 1
			}
			return hour
		})
		ui.Text(":").Style(ui.LiveOpacity(lit))
		digits(func() int { return now().Minute() })
		if o.Seconds {
			ui.Text(":")
			digits(func() int { return now().Second() })
		}
		ui.Show(func() bool { return where().twelve }, func() {
			ui.Text(func() string {
				am, pm := i18n.DayPeriods(where().locale, i18n.Abbreviated)
				if now().Hour() >= 12 {
					return pm
				}
				return am
			}).BaseStyle(s.MarginLeft(8)).Style(s.FontSize(kit.Rem(1)), s.TextColor(s.Palette.TextMuted))
		})
	})
}
