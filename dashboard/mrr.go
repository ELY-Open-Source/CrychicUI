package dashboard

import (
	"fmt"
	"math/big"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MRROptions word the card; Net takes the signed net new.
type MRROptions struct{ Title, New, Expansion, Churn, Net string }

// recurring is revenue now, its moves and their net.
type recurring struct {
	current, net, peak float64
	moves              [3]float64
}

// MRR shows recurring revenue split into new, expansion and churn.
func MRR[A, B, C, D ui.FloatValue](current A, new B, expansion C, churn D, currency string, o MRROptions) ui.Element {
	def(&o.Title, "MRR")
	def(&o.New, "New")
	def(&o.Expansion, "Expansion")
	def(&o.Churn, "Churn")
	def(&o.Net, "Net new %s")
	total, moves := num(current), [3]func() float64{num(new), num(expansion), num(churn)}
	now := ui.NewMemo(func() recurring {
		v := recurring{current: total()}
		bad := v.current < 0 || !finite(v.current) || currency == ""
		for i, read := range moves {
			v.moves[i] = read()
			bad = bad || v.moves[i] < 0 || !finite(v.moves[i])
			v.peak = max(v.peak, v.moves[i])
		}
		if bad {
			panic(fmt.Sprintf("dashboard: MRR %q needs finite amounts of zero or more and a currency", o.Title))
		}
		// Exact sum, rounded once, so cancellation keeps small nets.
		sum := big.NewFloat(v.moves[0]).SetPrec(2200)
		sum.Add(sum, big.NewFloat(v.moves[1])).Sub(sum, big.NewFloat(v.moves[2]))
		if v.net, _ = sum.Float64(); !finite(v.net) {
			panic(fmt.Sprintf("dashboard: MRR %q net overflows", o.Title))
		}
		if v.peak == 0 {
			v.peak = 1
		}
		return v
	})
	money := moneyText(currency)
	return card().Children(func() {
		kit.CardHead("repeat", o.Title, func() {
			kit.Chip(func() string {
				sign, net := "", now.Get().net
				if net > 0 {
					sign = "+"
				}
				return fmt.Sprintf(o.Net, sign+money(net))
			}, func() s.Color { return changeOf(now.Get().net) })
		})
		stack(bodyBase).Children(func() {
			typography.Money(func() float64 { return now.Get().current }, currency).Style(rem(1.8), bold)
			arrive := kit.Stagger()
			for i, row := range [...]struct {
				name, mark string
				ink        s.Color
			}{{o.New, "plus", s.Palette.Success}, {o.Expansion, "arrow-up-right", s.Palette.Accent}, {o.Churn, "minus", s.Palette.Danger}} {
				arrive(stack(s.Gap(6))).Children(func() {
					line().Children(func() {
						ui.Box().BaseStyle(middle, s.Size(24)).Style(kept, pill, s.Background(row.ink.Alpha(0.12)), s.TextColor(row.ink)).
							Children(func() { glyph(row.mark, 12) })
						ui.Text(row.name).Style(rem(0.85), restLine)
						typography.Money(func() float64 { return now.Get().moves[i] }, currency).Style(rem(0.85), bold, kept)
					})
					progress(always(row.name), func() float64 { return now.Get().moves[i] / now.Get().peak }, ui.NewAnimatedColor(row.ink, ui.Snappy))
				})
			}
		})
	})
}

// changeOf is green above zero, red below, else muted.
func changeOf(v float64) s.Color {
	switch {
	case v > 0:
		return s.Palette.Success
	case v < 0:
		return s.Palette.Danger
	}
	return s.Palette.TextMuted
}
