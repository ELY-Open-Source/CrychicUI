package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayProgressOptions tune a DayProgress.
type DayProgressOptions struct {
	// Format writes the elapsed percent; "%s of the day".
	Format string
}

// DayProgress fills a bar with the day elapsed.
func DayProgress(label string, o DayProgressOptions) ui.Element {
	if label == "" {
		panic("datetime: DayProgress needs a label")
	}
	def(&o.Format, "%s of the day")
	where := regional()
	percent := timed(func(now time.Time) (int64, time.Time) {
		from := midnight(now)
		length := tomorrow(now).Sub(from)
		n := int64(now.Sub(from) * 100 / length)
		return n, from.Add((length*time.Duration(n+1) + 99) / 100)
	})
	part := func() float64 { return float64(percent()) / 100 }
	return ui.Column().BaseStyle(s.Gap(6)).Style(wide).Children(func() {
		ui.Row().BaseStyle(apart).Style(wide).Children(func() {
			ui.Text(label).Style(bold)
			kit.Muted(func() string {
				return fmt.Sprintf(o.Format, i18n.FormatNumber(where().locale, part(), i18n.NumberOptions{Percent: true}))
			}).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		feedback.ProgressBar(label, part)
	})
}
