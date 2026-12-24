package finance

import (
	"fmt"
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MortgageOptions word the card; Year takes the year number.
type MortgageOptions struct{ Title, Payment, Year, Principal, Interest string }

// Mortgage charts principal against interest each year.
func Mortgage[P, R ui.FloatValue, Y s.IntValue](principal P, annualRate R, years Y, currency string, o MortgageOptions) ui.Element {
	now := terms(principal, annualRate, years, currency, "finance: Mortgage needs a positive principal, a rate and 1–50 years", func(l loan) {
		if !finite(l.interest) || !finite(l.peak()) {
			panic("finance: Mortgage yearly totals overflow")
		}
	})
	def(&o.Title, "Mortgage")
	def(&o.Payment, "Monthly payment")
	def(&o.Year, "Year %d")
	def(&o.Principal, "Principal")
	def(&o.Interest, "Interest")
	return card(8).Children(func() {
		kit.CardHead("house", o.Title, nil)
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			ui.Column().BaseStyle(s.Gap(2)).Children(func() {
				word(o.Payment, 0.8).Style(muted)
				money(func() float64 { return now.Get().payment }, currency, 1.6).Style(bold, kept)
			})
			loanChart(now).Label(o.Title)
			row(0, func() {
				ui.Text(fmt.Sprintf(o.Year, 1)).Style(rem(0.7), muted, s.Grow(1))
				ui.Show(func() bool { return now.Get().years > 1 }, func() {
					word(func() string { return fmt.Sprintf(o.Year, now.Get().years) }, 0.7).Style(muted)
				})
			})
			loanSplit(now, o.Principal, o.Interest, currency)
		})
	})
}

// peak is the most repaid in a year.
func (l loan) peak() float64 {
	peak := 0.0
	for _, y := range l.plan {
		peak = max(peak, y.principal+y.interest)
	}
	return peak
}

func loanChart(now *ui.Memo[loan]) ui.Element {
	chart := ui.Box().BaseStyle(s.Height(120)).Style(filled).Role(ui.RoleImage)
	grow := drawIn(800 * time.Millisecond)
	repaint(chart, now.Get)
	repaint(chart, grow.Get)
	return chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		l, k := now.Peek(), grow.Peek()
		peak, slot := l.peak(), r.W/float32(l.years)
		w := max(1, slot*0.7)
		for i, y := range l.plan {
			x := r.X + slot*float32(i) + (slot-w)/2
			hp, hi := r.H*float32(y.principal/peak)*k, r.H*float32(y.interest/peak)*k
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - hp, W: w, H: hp}, palette(p.Theme(), 0), 0)
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - hp - hi, W: w, H: hi}, palette(p.Theme(), 1), 0)
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Palette.Border, 0)
	}))
}

type year struct{ principal, interest float64 }

// amortize splits yearly payments; month k repays payment·(1+m)^-(n-k+1).
func amortize(payment, annualRate float64, years int) []year {
	plan := make([]year, years)
	n, m := years*12, annualRate/12
	for k := 1; k <= n; k++ {
		paid, owed := payment, 0.0
		if m > 0 {
			j := -float64(n-k+1) * math.Log1p(m)
			paid, owed = payment*math.Exp(j), payment*-math.Expm1(j)
		}
		plan[(k-1)/12].principal += paid
		plan[(k-1)/12].interest += owed
	}
	return plan
}
