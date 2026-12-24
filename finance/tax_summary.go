package finance

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TaxSummaryOptions word the card; Effective takes the rate.
type TaxSummaryOptions struct{ Title, Income, Deductions, Taxable, Tax, Effective, Keep string }

// taxes are the amounts of a tax summary.
type taxes struct{ income, deductions, taxable, tax float64 }

// TaxSummary shows income, deductions, taxable income and tax due.
func TaxSummary[I, D, R ui.FloatValue](income I, deductions D, rate R, currency string, o TaxSummaryOptions) ui.Element {
	readIncome, readDeductions, readRate := num(income), num(deductions), num(rate)
	now := checked(func() taxes {
		v, part := taxes{income: readIncome(), deductions: readDeductions()}, readRate()
		if v.income < 0 || v.deductions < 0 || part < 0 || part > 1 || !finite(v.income) || !finite(v.deductions) || !finite(part) || currency == "" {
			panic("finance: TaxSummary has invalid data")
		}
		v.taxable = max(0, v.income-v.deductions)
		v.tax = v.taxable * part
		return v
	})
	def(&o.Title, "Tax summary")
	def(&o.Income, "Income")
	def(&o.Deductions, "Deductions")
	def(&o.Taxable, "Taxable income")
	def(&o.Tax, "Tax due")
	def(&o.Effective, "%s effective")
	def(&o.Keep, "Take-home")
	earns := func() bool { return now.Get().income > 0 }
	due := func() float64 { return now.Get().tax }
	return card(8).Children(func() {
		kit.CardHead("landmark", o.Title, func() {
			ui.Show(earns, func() {
				kit.Chip(func() string {
					part := 0.0
					if v := now.Get(); v.income > 0 {
						part = v.tax / v.income
					}
					return fmt.Sprintf(o.Effective, fmt.Sprintf("%.1f%%", 100*part))
				}, s.Palette.Accent)
			})
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			arrive := kit.Stagger()
			for i, part := range []struct {
				name, mark string
				value      func() float64
			}{
				{o.Income, "arrow-down-left", func() float64 { return now.Get().income }},
				{o.Deductions, "minus", func() float64 { return now.Get().deductions }},
				{o.Taxable, "equal", func() float64 { return now.Get().taxable }},
			} {
				arrive(ui.Row().BaseStyle(across, s.Gap(8)).Style(filled)).Children(func() {
					tile(part.mark, hue(always(i)), 7)
					line(part.name, 0.85).Style(rest)
					money(part.value, currency, 0.85).Style(kept)
				})
			}
			ui.Row().BaseStyle(across, s.PaddingTop(12), s.MarginTop(4)).Style(filled, above).Children(func() {
				ui.Text(o.Tax).Style(bold, rest, s.SingleLine(true))
				money(due, currency, 1.3).Style(bold, kept)
			})
			ui.Show(earns, func() { takeHome(now, o, currency) })
		})
	})
}

// takeHome splits the income, keeping its last good sum.
func takeHome(now *ui.Memo[taxes], o TaxSummaryOptions, currency string) {
	var last taxes
	held := func() taxes {
		if v := now.Get(); v.income > 0 {
			last = v
		}
		return last
	}
	split([]func() float64{func() float64 { return max(0, held().income-held().tax) }, func() float64 { return held().tax }},
		[]string{o.Keep, o.Tax}, currency)
}
