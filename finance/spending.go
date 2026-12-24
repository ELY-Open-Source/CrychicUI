package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spend is one category's spending.
type Spend struct {
	ID, Category string
	Amount       float64
}

// SpendingOptions word the card.
type SpendingOptions struct{ Title string }

// Spending shows a split bar and each category's share.
func Spending[V ui.ListValue[Spend]](rows V, currency string, o SpendingOptions) ui.Element {
	def(&o.Title, "Spending")
	list := listed(rows, func(r Spend) string { return r.ID }, fmt.Sprintf("finance: Spending %q", o.Title), func(all []Spend) {
		if len(all) == 0 || currency == "" {
			panic("finance: Spending needs rows and a currency")
		}
		for _, r := range all {
			if r.Category == "" || r.Amount < 0 || !finite(r.Amount) {
				panic(fmt.Sprintf("finance: Spending row %q needs a finite amount of zero or more", r.Category))
			}
		}
	})
	sum := checked(func() float64 {
		v := list.sum(func(r Spend) float64 { return r.Amount })
		if !finite(v) {
			panic("finance: Spending total overflows")
		}
		return v
	})
	shares := ui.NewMemoFunc(func() []float64 {
		out := make([]float64, list.count())
		for i, r := range list.all.Get() {
			if sum.Get() > 0 {
				out[i] = r.Amount / sum.Get()
			}
		}
		return out
	}, nil)
	return card(8).Children(func() {
		kit.CardHead("chart-pie", o.Title, func() { money(sum.Get, currency, 1).Style(bold, kept) })
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			spendBar(shares).Label(o.Title)
			ui.Column().BaseStyle(s.Gap(8)).Style(filled).Children(func() {
				arrive := kit.Stagger()
				list.each(func(_ string, item func() Spend, at func() int) {
					arrive(ui.Row().BaseStyle(across, s.Gap(10)).Style(filled)).Children(func() {
						dot(hue(at), 10)
						line(func() string { return item().Category }, 0.85).Style(rest)
						figure(func() string {
							part := 0.0
							if all := shares.Get(); at() < len(all) {
								part = all[at()]
							}
							return fmt.Sprintf("%.0f%%", 100*part)
						}, 0.75).Style(muted)
						money(func() float64 { return item().Amount }, currency, 0.85).Style(bold, kept)
					})
				})
			})
		})
	})
}

func spendBar(shares *ui.Memo[[]float64]) ui.Element {
	bar := ui.Box().BaseStyle(s.Height(12)).Style(filled, pill, surface).Role(ui.RoleImage)
	grow := drawIn(700 * time.Millisecond)
	repaint(bar, shares.Get)
	repaint(bar, grow.Get)
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		x, gap := r.X, r.H/6
		for i, part := range shares.Peek() {
			w := r.W * float32(part) * grow.Peek()
			if w > gap {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w - gap, H: r.H}, palette(p.Theme(), i), 0)
			}
			x += w
		}
	}))
}
