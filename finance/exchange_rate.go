package finance

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExchangeRateOptions add a trend line; Per takes code, rate, code.
type ExchangeRateOptions struct {
	// Points follow; nil or none draws no line.
	Points func() []float64
	Per    string
}

// ExchangeRate shows a pair "BASE/QUOTE" with rate, change and trend.
func ExchangeRate[R, C ui.FloatValue](pair string, rate R, change C, o ExchangeRateOptions) ui.Element {
	base, quote, ok := strings.Cut(pair, "/")
	readRate, readChange := num(rate), num(change)
	now := checked(func() (v struct{ rate, change float64 }) {
		v.rate, v.change = readRate(), readChange()
		if !ok || base == "" || quote == "" || strings.Contains(quote, "/") || v.rate <= 0 || !finite(v.rate) || !finite(v.change) || !finite(1/v.rate) {
			panic(fmt.Sprintf("finance: ExchangeRate %q needs a BASE/QUOTE pair, a positive rate and a finite change", pair))
		}
		return v
	})
	trend := checked(func() []float64 {
		if o.Points == nil {
			return nil
		}
		points := o.Points()
		if len(points) == 1 {
			panic(fmt.Sprintf("finance: ExchangeRate %q needs two or more points", pair))
		}
		return points
	})
	def(&o.Per, "1 %s = %s %s")
	moved := func() float64 { return now.Get().change }
	return card(8, s.Gap(12), s.Padding(12)).Children(func() {
		row(12, func() {
			ui.Row().Style(kept).Children(func() {
				coin(base, 0)
				coin(quote, 1).Style(s.MarginStart(kit.Space(-1.5)))
			})
			stack(2, func() {
				ui.Text(pair).Style(bold, filled, s.MinWidth(0), s.SingleLine(true))
				line(func() string { return fmt.Sprintf(o.Per, quote, fmt.Sprintf("%.4f", 1/now.Get().rate), base) }, 0.75).Style(muted, filled)
			})
			ui.Column().BaseStyle(s.Align(s.End), s.Gap(4)).Style(kept).Children(func() {
				figure(func() string { return fmt.Sprintf("%.4f", now.Get().rate) }, 1.2).Style(bold)
				changePill(moved)
			})
		})
		ui.Show(func() bool { return len(trend.Get()) > 1 }, func() {
			sparkline(pair, trend.Get, func() s.Color {
				if moved() == 0 {
					return s.Palette.Accent
				}
				return changeInk(moved())
			}, s.Height(48)).Style(filled)
		})
	})
}

// coin is a round currency code in its palette tint.
func coin(code string, i int) ui.Element {
	c, ink := ui.Current(), hue(always(i))
	back := func() s.Color { return ink().Mix(c.Theme().Resolve(s.Palette.Background), 0.82) }
	return ui.Box().BaseStyle(centered, s.Size(40)).
		Style(kept, pill, s.Background(back), s.BorderWidth(2), s.BorderColor(s.Palette.Background)).
		Children(func() { word(code, 0.6).Style(bold, s.TextColor(ink)) })
}
