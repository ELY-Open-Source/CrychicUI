package datetime

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// TimeAgoOptions tune a TimeAgo.
type TimeAgoOptions struct {
	// Now covers under a minute; Minutes, Hours, Days format counts.
	Now, Minutes, Hours, Days string
}

// TimeAgo says how long ago at was, updating on time.
func TimeAgo(at func() time.Time, o TimeAgoOptions) ui.Element {
	const bad = "datetime: TimeAgo needs a time"
	if at == nil {
		panic(bad)
	}
	def(&o.Now, "just now")
	def(&o.Minutes, "%d min ago")
	def(&o.Hours, "%d h ago")
	def(&o.Days, "%d d ago")
	where := regional()
	text := timed(func(now time.Time) (string, time.Time) {
		then := at()
		if then.IsZero() {
			panic(bad)
		}
		ago := max(now.Sub(then), 0)
		written, step := o.Now, time.Minute
		switch {
		case ago < time.Minute:
		case ago < time.Hour:
			written = fmt.Sprintf(o.Minutes, int(ago/time.Minute))
		case ago < 24*time.Hour:
			written, step = fmt.Sprintf(o.Hours, int(ago/time.Hour)), time.Hour
		case ago < 7*24*time.Hour:
			written, step = fmt.Sprintf(o.Days, int(ago/(24*time.Hour))), 24*time.Hour
		default:
			return where().write(then, "yMMMd"), time.Time{}
		}
		return written, now.Add(step - ago%step)
	})
	return fades(ui.Text(text)).Tooltip(func() string { return where().write(at(), "yMMMdjm") })
}
