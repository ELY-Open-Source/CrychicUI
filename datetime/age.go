package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AgeOptions tune an Age.
type AgeOptions struct {
	// Unit follows the number; "years" when empty.
	Unit string
}

// Age counts whole years since birth; digits roll.
func Age(birth func() time.Time, o AgeOptions) ui.Element {
	if birth == nil {
		panic("datetime: Age requires non-nil birth")
	}
	def(&o.Unit, "years")
	years := timed(func(now time.Time) (int, time.Time) {
		born := birth()
		if born.IsZero() || born.After(now) {
			panic(fmt.Sprintf("datetime: Age needs a birth date before now, not %v", born))
		}
		n := now.Year() - born.Year()
		if now.Month() < born.Month() || now.Month() == born.Month() && now.Day() < born.Day() {
			n--
		}
		return n, time.Date(born.Year()+n+1, born.Month(), born.Day(), 0, 0, 0, 0, now.Location())
	})
	root := ui.Row().BaseStyle(line, s.Gap(8)).Style(start).Role(ui.RoleText).
		Label(func() string { return fmt.Sprintf("%d %s", years(), o.Unit) })
	return root.Children(func() {
		motion.RollingDigits(func() int64 { return int64(years()) })
		kit.Muted(o.Unit)
	})
}
