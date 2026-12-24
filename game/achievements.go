package game

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Achievement is one goal; Goal 0 means no progress bar.
type Achievement struct {
	ID, Name, Text, Icon, When string
	Goal, Progress             int
	Unlocked                   bool
}

// AchievementsOptions word the list; Count takes unlocked and total.
type AchievementsOptions struct{ Title, Count, Progress string }

// Achievements lists locked and unlocked achievements.
func Achievements[L ui.ListValue[Achievement]](list L, o AchievementsOptions) ui.Element {
	def(&o.Title, "Achievements")
	bad := fmt.Sprintf("game: Achievements %q needs achievements", o.Title)
	read, id := kit.List[Achievement](list), func(a Achievement) string { return a.ID }
	if read == nil {
		panic(bad)
	}
	now := checked(read, id, fmt.Sprintf("game: Achievements %q", o.Title), func(all []Achievement) {
		if len(all) == 0 {
			panic(bad)
		}
		for _, a := range all {
			if a.Icon == "" || a.Goal < 0 || a.Progress < 0 || a.Progress > a.Goal {
				panic(fmt.Sprintf("game: Achievements %q needs an icon and 0 <= progress <= goal", a.Name))
			}
		}
		unique("Achievements", names(all, func(a Achievement) string { return a.Name }))
	})
	def(&o.Count, "%d of %d unlocked")
	def(&o.Progress, "%d / %d")
	root := card().Role(ui.RoleList).Label(o.Title)
	return root.Children(func() {
		kit.CardHead("medal", o.Title, func() {
			kit.Chip(func() string {
				got := 0
				for _, a := range now.Get() {
					if a.Unlocked {
						got++
					}
				}
				return fmt.Sprintf(o.Count, got, len(now.Get()))
			}, s.Palette.Warning)
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			rows(now.Get, id, func(_ string, _ func() int, item func() Achievement) {
				arrive(achievementRow(item, o.Progress))
			})
		})
	})
}

var rowLook = s.Of(filled, eased, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))

// achievementRow is a goal with its badge or progress.
func achievementRow(item func() Achievement, progress string) ui.Element {
	open := func() bool { return item().Unlocked }
	row := ui.Box().BaseStyle(across, s.Gap(12), s.Padding(8)).Style(rowLook, s.Radius(kit.Radius(1)))
	return row.Children(func() {
		ui.Show(open, func() {
			turnIn(tile(func() string { return item().Icon }, always(s.Palette.Warning), 10), 0.6, -15, 0)
		}, func() { tile("lock", always(s.Palette.TextMuted), 10) })
		ui.Column().BaseStyle(s.Gap(3)).Style(flexible).Children(func() {
			ui.Text(func() string { return item().Name }).Style(rem(0.85), bold, fullLine,
				s.When(func() bool { return !open() }, inked(s.Palette.TextMuted)))
			ui.Show(func() bool { return item().Text != "" }, func() {
				kit.Muted(func() string { return item().Text }).Style(rem(0.72), filled)
			})
			ui.Show(func() bool { return !open() && item().Goal > 0 }, func() {
				ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
					ui.Box().Style(flexible).Children(func() {
						meter(func() string { return item().Name }, func() float64 {
							return float64(item().Progress) / float64(max(1, item().Goal))
						}, steady(s.Palette.Accent), 1.25)
					})
					kit.Muted(func() string { return fmt.Sprintf(progress, item().Progress, item().Goal) }).Style(mono, rem(0.65), kept)
				})
			})
		})
		ui.Show(open, func() {
			ui.Column().BaseStyle(s.Gap(2), s.Align(s.End)).Style(kept).Children(func() {
				glyph("circle-check", 16).Style(inked(s.Palette.Success), s.AlignSelf(s.End))
				ui.Show(func() bool { return item().When != "" }, func() {
					kit.Muted(func() string { return item().When }).Style(rem(0.65), kept)
				})
			})
		})
	})
}
