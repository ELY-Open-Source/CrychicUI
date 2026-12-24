package finance

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoanCalcOptions word the card; Year and Years take the term.
type LoanCalcOptions struct{ Title, Payment, Amount, Rate, Term, Year, Years, Principal, Interest string }

// loan is a loan's terms and what follows from them.
type loan struct {
	principal, rate   float64
	years             int
	payment, interest float64
	plan              []year
}

// LoanCalc shows the monthly payment and cost split; rolls.
func LoanCalc[P, R ui.FloatValue, Y s.IntValue](principal P, annualRate R, years Y, currency string, o LoanCalcOptions) ui.Element {
	now := terms(principal, annualRate, years, currency, "finance: LoanCalc needs a positive principal, a rate, 1–50 years and a currency", func(l loan) {
		if !finite(l.interest) {
			panic("finance: LoanCalc interest overflows")
		}
		if !finite(l.rate * 100) {
			panic("finance: LoanCalc rate overflows")
		}
	})
	def(&o.Title, "Loan")
	def(&o.Payment, "Monthly payment")
	def(&o.Amount, "Amount")
	def(&o.Rate, "Rate")
	def(&o.Term, "Term")
	def(&o.Year, "%d year")
	def(&o.Years, "%d years")
	def(&o.Principal, "Principal")
	def(&o.Interest, "Interest")
	text := moneyText(currency)
	return card(8).Children(func() {
		kit.CardHead("calculator", o.Title, nil)
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Children(func() {
				word(o.Payment, 0.8).Style(muted)
				money(func() float64 { return now.Get().payment }, currency, 1.8).Style(bold, kept)
			})
			row(8, func() {
				fact(o.Amount, func() string { return text(now.Get().principal) })
				fact(o.Rate, func() string { return fmt.Sprintf("%.2f%%", now.Get().rate*100) })
				fact(o.Term, func() string {
					n := now.Get().years
					if n == 1 {
						return fmt.Sprintf(o.Year, n)
					}
					return fmt.Sprintf(o.Years, n)
				})
			})
			loanSplit(now, o.Principal, o.Interest, currency)
		})
	})
}

// terms follows a loan; bad values panic with bad.
func terms[P, R ui.FloatValue, Y s.IntValue](principal P, annualRate R, years Y, currency, bad string, check func(loan)) *ui.Memo[loan] {
	readPrincipal, readRate, readYears := num(principal), num(annualRate), whole(years)
	return checked(func() loan {
		l := loan{principal: readPrincipal(), rate: readRate(), years: readYears()}
		if l.principal <= 0 || l.rate < 0 || l.years <= 0 || l.years > 50 || !finite(l.principal) || !finite(l.rate) || currency == "" {
			panic(bad)
		}
		l.payment = loanPayment(l.principal, l.rate, l.years)
		l.plan = amortize(l.payment, l.rate, l.years)
		for _, y := range l.plan {
			l.interest += y.interest
		}
		check(l)
		return l
	})
}

func loanSplit(now *ui.Memo[loan], principal, interest, currency string) {
	split([]func() float64{func() float64 { return now.Get().principal }, func() float64 { return now.Get().interest }},
		[]string{principal, interest}, currency)
}

func loanPayment(principal, annualRate float64, years int) float64 {
	n := float64(years) * 12
	monthly := annualRate / 12
	if monthly == 0 {
		return principal / n
	}
	denominator := -math.Expm1(-n * math.Log1p(monthly))
	payment := principal * (monthly / denominator)
	if payment <= 0 || !finite(payment) {
		panic("finance: loan payment overflow")
	}
	return payment
}
