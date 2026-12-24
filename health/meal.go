package health

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dish is a logged meal with its nutrients in grams.
type Dish struct {
	Name, Kind, At      string
	Calories            int
	Protein, Carbs, Fat int
	Items               []string
	Photo               ui.ImageSource
}

// MealOptions word the card; Names are protein, carbs and fat.
type MealOptions struct {
	Kcal, Grams string
	Names       [3]string
}

// Meal shows a meal with its photo, energy and nutrients.
func Meal(dish func() Dish, o MealOptions) ui.Element {
	now := ui.NewMemoFunc(func() (d Dish) {
		if dish != nil {
			d = dish()
		}
		if strings.TrimSpace(d.Name) == "" || d.Calories < 0 || d.Calories > 1e5 || d.Protein < 0 || d.Carbs < 0 || d.Fat < 0 ||
			d.Protein > 1e4 || d.Carbs > 1e4 || d.Fat > 1e4 {
			panic(fmt.Sprintf("health: Meal %q needs a name and nutrients of 0 or more", d.Name))
		}
		return d
	}, nil)
	def(&o.Kcal, "%s kcal")
	def(&o.Grams, "%dg")
	for i, n := range [...]string{"Protein", "Carbs", "Fat"} {
		def(&o.Names[i], n)
	}
	inks := macroInks()
	number := grouped()
	return card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Children(func() {
		mealBand(now)
		ui.Column().BaseStyle(s.Gap(10), s.Padding(14)).Style(filled).Children(func() {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				ui.Column().BaseStyle(wordsBase).Style(flexible).Children(func() {
					ui.Text(func() string { return now.Get().Name }).Style(rem(0.95), bold, filled)
					ui.Show(func() bool { return now.Get().At != "" }, func() {
						kit.Muted(func() string { return now.Get().At }).Style(rem(0.72), fullLine)
					})
				})
				ui.Box().BaseStyle(across, s.Gap(4)).Style(kept, s.TextColor(s.Palette.Danger)).Children(func() {
					glyph("flame", 14)
					kit.Numeric(func() string { return fmt.Sprintf(o.Kcal, number(now.Get().Calories)) }).Style(rem(0.85), bold, kept)
				})
			})
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				for i, ink := range inks {
					arrive(ui.Column().BaseStyle(wordsBase, s.Padding(8)).Style(flexible, s.Basis(0), s.Radius(kit.Radius(1)),
						s.Background(func() s.Color { return ink().Alpha(0.1) }))).Children(func() {
						kit.Numeric(func() string {
							d := now.Get()
							return fmt.Sprintf(o.Grams, [3]int{d.Protein, d.Carbs, d.Fat}[i])
						}).Style(rem(0.9), bold, s.TextColor(ink), fullLine)
						kit.Muted(o.Names[i]).Style(rem(0.66), fullLine)
					})
				}
			})
			places(func() int { return len(now.Get().Items) }, func(i int) {
				ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
					ui.Box().BaseStyle(s.Size(5)).Style(kept, s.Radius(999), s.Background(s.Palette.TextMuted))
					ui.Text(func() string {
						if items := now.Get().Items; i < len(items) {
							return items[i]
						}
						return ""
					}).Style(rem(0.78), flexible)
				})
			})
		})
	})
}

// mealBand is the photo, or a mark, and the kind.
func mealBand(now *ui.Memo[Dish]) {
	ui.Box().BaseStyle(s.Height(120)).Style(filled, s.Overflow(s.Clip), s.Background(s.Palette.Warning.Alpha(0.14))).Children(func() {
		ui.Show(func() bool { return now.Get().Photo != nil }, func() {
			ui.Image(func() ui.ImageSource { return now.Get().Photo }).Fit(ui.Cover).Style(s.Size(s.Fill))
		}, func() {
			ui.Box().BaseStyle(centered).Style(s.Size(s.Fill), s.TextColor(s.Palette.Warning)).Children(func() { glyph("utensils", 36) })
		})
		ui.Show(func() bool { return now.Get().Kind != "" }, func() {
			ui.Box().Style(s.Position(s.Absolute), s.Left(kit.Space(3)), s.Top(kit.Space(3))).Children(func() {
				kit.Chip(func() string { return now.Get().Kind }, s.Palette.Warning)
			})
		})
	})
}
