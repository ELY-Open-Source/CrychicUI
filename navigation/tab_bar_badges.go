package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	badgeBase = s.Of(across, s.Padding(0, 6))
	badgeLook = s.Of(snappy, round, muted, s.Background(s.Palette.Surface))
	badgeOn   = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// TabBarBadges are tabs with count badges whose digits roll.
func TabBarBadges[V ui.ListValue[int]](label string, names []string, counts V, active *ui.Signal[string]) ui.Element {
	tabs("TabBarBadges", label, names, active)
	short := fmt.Sprintf("navigation: TabBarBadges %q needs a count per tab", label)
	read := kit.List[int](counts)
	if read == nil {
		panic(short)
	}
	count := func(i int) int {
		now := read()
		if len(now) != len(names) {
			panic(short)
		}
		if now[i] < 0 {
			panic(fmt.Sprintf("navigation: TabBarBadges %q counts must not be negative", label))
		}
		return now[i]
	}
	parts, slide, size := tabRow("TabBarBadges", label, names, active), slides(), kit.Rem(0.75)
	return parts.List.BaseStyle(tabsBase).Children(func() {
		for i, name := range names {
			on := func() bool { return active.Get() == name }
			underlined(parts.Tab(), name, on, slide, func() {
				ui.Row().BaseStyle(badgeBase).Style(badgeLook, s.When(on, badgeOn)).Children(func() {
					motion.RollingDigits(func() int64 { return int64(count(i)) }).Style(s.FontSize(size))
				})
			})
		}
	})
}
