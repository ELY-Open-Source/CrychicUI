package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavingsGoalOptions word the card; Icon is a Lucide name.
type SavingsGoalOptions struct{ Icon, Target, Of, Left, Reached string }

// SavingsGoal shows saved progress toward a target date.
func SavingsGoal[S, T ui.FloatValue](name string, saved S, target T, date, currency string, o SavingsGoalOptions) ui.Element {
	readSaved, readTarget := num(saved), num(target)
	now := checked(func() (v struct{ saved, target float64 }) {
		v.saved, v.target = readSaved(), readTarget()
		if name == "" || v.saved < 0 || v.target <= 0 || !finite(v.saved) || !finite(v.target) || date == "" || currency == "" {
			panic(fmt.Sprintf("finance: SavingsGoal %q needs saved of zero or more, a positive target and a date", name))
		}
		return v
	})
	def(&o.Icon, "piggy-bank")
	def(&o.Target, "Target %s")
	def(&o.Of, "of %s")
	def(&o.Left, "%s to go")
	def(&o.Reached, "Goal reached")
	part := func() float64 { return min(1, now.Get().saved/now.Get().target) }
	done := func() bool { return now.Get().saved >= now.Get().target }
	ink := pick(done, s.Palette.Success, s.Palette.Accent)
	text := moneyText(currency)
	return card(8, stackBase).Children(func() {
		row(12, func() {
			tile(o.Icon, ink, 10)
			stack(2, func() {
				ui.Text(name).Style(bold, filled, s.MinWidth(0), s.SingleLine(true))
				dated(always(fmt.Sprintf(o.Target, date)))
			})
			figure(func() string { return fmt.Sprintf("%.0f%%", 100*part()) }, 1.1).Style(bold, s.TextColor(ink))
		})
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6)).Style(filled).Children(func() {
			money(func() float64 { return now.Get().saved }, currency, 1.5).Style(bold, kept)
			ui.Text(func() string { return fmt.Sprintf(o.Of, text(now.Get().target)) }).BaseStyle(s.PaddingBottom(2)).Style(muted, rem(0.8), kept)
		})
		level(name, part, ink, 2.5)
		ui.Show(done, func() {
			kit.Arrive(kit.Chip(o.Reached, s.Palette.Success).Style(s.AlignSelf(s.Start)), popping, 0)
		}, func() {
			figure(func() string { return fmt.Sprintf(o.Left, text(max(0, now.Get().target-now.Get().saved))) }, 0.8).Style(muted)
		})
	})
}
