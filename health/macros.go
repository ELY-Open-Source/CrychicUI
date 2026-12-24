package health

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Macro is grams eaten of a nutrient against a goal.
type Macro struct{ Grams, Goal int }

// MacrosOptions word the card; Names are protein, carbs and fat.
type MacrosOptions struct {
	Title, Of, Share string
	Names            [3]string
}

// Macros shows protein, carbs and fat with an energy split.
func Macros(macros func() [3]Macro, o MacrosOptions) ui.Element {
	def(&o.Title, "Macros")
	now := ui.NewMemo(func() (all [3]Macro) {
		if macros != nil {
			all = macros()
		}
		for i, m := range all {
			if m.Grams < 0 || m.Goal < 1 || m.Grams > 1e5 || m.Goal > 1e5 {
				panic(fmt.Sprintf("health: Macros %q macro %d needs grams of 0 to 100,000 and a goal", o.Title, i))
			}
		}
		return all
	})
	def(&o.Of, "%dg of %dg")
	def(&o.Share, "%d%%")
	for i, n := range [...]string{"Protein", "Carbs", "Fat"} {
		def(&o.Names[i], n)
	}
	// split is each macro's share of the energy.
	split := func() (shares [3]float64) {
		total := 0.0
		for i, m := range now.Get() {
			shares[i] = float64(m.Grams) * [3]float64{4, 4, 9}[i]
			total += shares[i]
		}
		for i := range shares {
			shares[i] /= max(1, total)
		}
		return shares
	}
	inks := macroInks()
	return card(stackBase).Role(ui.RoleGroup).Children(func() {
		ui.Text(o.Title).Style(rem(0.9), bold, fullLine)
		ui.Box().BaseStyle(across, s.Height(12), s.Gap(2)).Style(filled).Children(func() {
			for i, ink := range inks {
				ui.Show(func() bool { return now.Get()[i].Grams > 0 }, func() {
					seg := ui.Box().Style(s.Grow(func() float64 { return split()[i] }), s.Basis(0), s.Height(s.Fill),
						s.Radius(999), s.Background(ink))
					kit.Arrive(seg, kit.From{Fade: 1}, 0)
				})
			}
		})
		ui.Column().BaseStyle(s.Gap(10)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, ink := range inks {
				arrive(ui.Column().BaseStyle(s.Gap(4)).Style(filled)).Children(func() {
					ui.Box().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
						ui.Box().BaseStyle(dotBase).Style(kept, s.Radius(999), s.Background(ink))
						ui.Text(o.Names[i]).Style(rem(0.82), bold, restLine)
						kit.Muted(func() string { return fmt.Sprintf(o.Share, int(math.Round(split()[i]*100))) }).Style(rem(0.7), kept)
						kit.Numeric(func() string { return fmt.Sprintf(o.Of, now.Get()[i].Grams, now.Get()[i].Goal) }).
							Style(rem(0.76), bold, kept)
					})
					meter(o.Names[i], func() float64 { return float64(now.Get()[i].Grams) / float64(now.Get()[i].Goal) }, ui.AnimateColorTo(func() s.Color {
						if m := now.Get()[i]; m.Grams > m.Goal {
							return s.Palette.Danger
						}
						return ink()
					}, ui.Snappy))
				})
			}
		})
	})
}

// macroInks are the inks of protein, carbs and fat.
func macroInks() [3]func() s.Color {
	return [3]func() s.Color{always(s.Palette.Accent), always(s.Palette.Warning), blend(s.Palette.Danger, s.Palette.Warning, 0.4)}
}
