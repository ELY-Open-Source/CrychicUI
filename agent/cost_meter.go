package agent

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CostMeterOptions word the label, budget and share.
type CostMeterOptions struct {
	Label, Budget, Used string
}

var stackBase = s.Of(s.Gap(8), s.Padding(12))

// CostMeter shows spend against a budget; digits roll.
func CostMeter[A, B ui.FloatValue](amount A, budget B, currency string, o CostMeterOptions) ui.Element {
	spent, most := num(amount), num(budget)
	now := valid(func() [2]float64 { return [2]float64{spent(), most()} }, func(v [2]float64) bool {
		return v[0] >= 0 && !math.IsInf(v[0], 0) && v[1] > 0 && !math.IsInf(v[1], 0) && currency != ""
	}, func(v [2]float64) string {
		return fmt.Sprintf("agent: CostMeter needs a finite amount, a budget and a currency, got %v of %v", v[0], v[1])
	})
	def(&o.Label, "Spend this month")
	def(&o.Budget, "Budget")
	def(&o.Used, "%.0f%% used")
	share := func() float64 { return now.Get()[0] / now.Get()[1] }
	ink := meterInk(share)
	root := ui.Column().BaseStyle(stackBase).Style(panel, rounded()).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		ui.Row().BaseStyle(across, s.Gap(8)).Style(filled).Children(func() {
			tile("coins", always(s.Palette.Accent), 7)
			note(o.Label, 0.85).Style(restLine)
			kit.Numeric(func() string { return fmt.Sprintf(o.Used, share()*100) }).Style(rem(0.75), s.TextColor(ink))
		})
		typography.Money(func() float64 { return now.Get()[0] }, currency).Style(bold, rem(1.5))
		bar(share, ui.AnimateColorTo(ink, ui.Snappy).Get)
		ui.Row().BaseStyle(across, s.Gap(4)).Style(filled).Children(func() {
			note(o.Budget, 0.75).Style(s.Grow(1))
			typography.Money(func() float64 { return now.Get()[1] }, currency).Style(rem(0.75), muted)
		})
	})
}
