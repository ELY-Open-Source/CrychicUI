package health

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GoalStreakOptions word the card; Day and Days take the streak.
type GoalStreakOptions struct{ Title, Day, Days, Best, Met, Missed string }

// streak is the run up to today, and the best.
type streak struct {
	days      []bool
	run, best int
}

// GoalStreak counts days in a row a goal was met.
func GoalStreak[V ui.ListValue[bool]](days V, o GoalStreakOptions) ui.Element {
	def(&o.Title, "Goal streak")
	bad := fmt.Sprintf("health: GoalStreak %q needs 1 to 31 days", o.Title)
	read := kit.List[bool](days)
	if read == nil {
		panic(bad)
	}
	now := ui.NewMemoFunc(func() streak {
		v := streak{days: read()}
		if len(v.days) == 0 || len(v.days) > 31 {
			panic(bad)
		}
		for _, met := range v.days {
			if met {
				v.run++
			} else {
				v.run = 0
			}
			v.best = max(v.best, v.run)
		}
		return v
	}, nil)
	def(&o.Day, "%d day in a row")
	def(&o.Days, "%d days in a row")
	def(&o.Best, "Best %d")
	def(&o.Met, "Day %d, met")
	def(&o.Missed, "Day %d, missed")
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Box().BaseStyle(headBase).Style(filled).Children(func() {
			flame := tile("flame", func() s.Color {
				if now.Get().run == 0 {
					return s.Palette.TextMuted
				}
				return s.Palette.Warning
			}, 12)
			kit.Arrive(flame, kit.From{Scale: 0.5, Fade: 1}, 0)
			ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
				kit.Muted(o.Title).Style(rem(0.72), fullLine)
				kit.Numeric(func() string {
					if n := now.Get().run; n != 1 {
						return fmt.Sprintf(o.Days, n)
					}
					return fmt.Sprintf(o.Day, 1)
				}).Style(rem(1.15), bold, fullLine)
			})
			kit.Chip(func() string { return fmt.Sprintf(o.Best, now.Get().best) }, s.Palette.Accent)
		})
		ui.Box().BaseStyle(across, s.Gap(6)).Style(filled, s.Wrap(true)).Children(func() {
			places(func() int { return len(now.Get().days) }, func(i int) {
				met := func() bool { return i < len(now.Get().days) && now.Get().days[i] }
				tail := func() bool { return met() && i >= len(now.Get().days)-now.Get().run }
				dot := ui.Box().BaseStyle(s.Size(20)).Style(kept, s.Radius(999),
					s.When(func() bool { return !met() }, s.BorderWidth(1), s.BorderColor(s.Palette.Border)),
					s.When(met, s.Background(s.Palette.Warning.Alpha(0.35))),
					s.When(tail, s.Background(s.Palette.Warning)))
				dot.Label(func() string {
					if met() {
						return fmt.Sprintf(o.Met, i+1)
					}
					return fmt.Sprintf(o.Missed, i+1)
				})
				kit.Arrive(dot, kit.From{Scale: 0.3, Fade: 1}, time.Duration(i)*25*time.Millisecond)
			})
		})
	})
}
