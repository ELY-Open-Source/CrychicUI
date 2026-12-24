package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeadlineBadgeOptions tune a DeadlineBadge.
type DeadlineBadgeOptions struct {
	// Overdue and Today are copy; Later formats days left.
	Overdue, Today, Later string
}

var deadlineBase = s.Of(side, s.Padding(2, 8))

// DeadlineBadge says how far off due is; overdue pulses.
func DeadlineBadge(due func() time.Time, o DeadlineBadgeOptions) ui.Element {
	const bad = "datetime: DeadlineBadge needs a due date"
	if due == nil {
		panic(bad)
	}
	def(&o.Overdue, "Overdue")
	def(&o.Today, "Due today")
	def(&o.Later, "In %d d")
	left := daysTo(due, bad)
	pulse := ui.NewAnimated(1, ui.Animation{})
	ui.Watch(func() bool { return left() < 0 }, func(late, _ bool) {
		pulse.Jump(1)
		if late {
			pulse.Play([]ui.Keyframe{{Value: 1}, {At: 600 * time.Millisecond, Value: 1.06, Ease: ui.EaseInOut},
				{At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		}
	})
	return ui.Row().BaseStyle(deadlineBase).Style(start, pill, smooth, s.TextColor(s.Palette.AccentText),
		ui.LivePose(ui.AnimatedPose{Scale: pulse}), s.Background(func() s.Color {
			switch n := left(); {
			case n < 0:
				return s.Palette.Danger
			case n == 0:
				return s.Palette.Warning
			}
			return s.Palette.Accent
		})).Children(func() {
		fades(ui.Text(func() string {
			switch n := left(); {
			case n < 0:
				return o.Overdue
			case n == 0:
				return o.Today
			default:
				return fmt.Sprintf(o.Later, n)
			}
		})).Style(bold, s.FontSize(kit.Rem(0.85)))
	})
}

// daysTo counts days until due, which panics if zero.
func daysTo(due func() time.Time, bad string) func() int {
	return timed(func(now time.Time) (int, time.Time) {
		at := due()
		if at.IsZero() {
			panic(bad)
		}
		return days(now, at), tomorrow(now)
	})
}
