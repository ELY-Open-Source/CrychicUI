package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlowMonth is one month's incoming and outgoing cash.
type FlowMonth struct {
	ID, Label string
	In, Out   float64
}

// CashFlowOptions word the card; Net takes the signed net.
type CashFlowOptions struct{ Title, In, Out, Net string }

// flowTotals sums the months; peak is the tallest bar.
type flowTotals struct{ in, out, peak float64 }

// CashFlow charts monthly in and out; hover shows a month.
func CashFlow[V ui.ListValue[FlowMonth]](months V, currency string, o CashFlowOptions) ui.Element {
	def(&o.Title, "Cash flow")
	label := func(m FlowMonth) string { return m.Label }
	list := listed(months, func(m FlowMonth) string { return m.ID }, fmt.Sprintf("finance: CashFlow %q", o.Title), func(all []FlowMonth) {
		if len(all) == 0 || len(all) > 24 || currency == "" {
			panic("finance: CashFlow needs 1–24 months and a currency")
		}
		for i, m := range all {
			if m.Label == "" || m.In < 0 || m.Out < 0 || !finite(m.In) || !finite(m.Out) || twins(all, i, label) {
				panic(fmt.Sprintf("finance: CashFlow month %q needs a unique label and amounts of zero or more", m.Label))
			}
		}
	})
	totals := checked(func() (t flowTotals) {
		for _, m := range list.all.Get() {
			t.peak = max(t.peak, m.In, m.Out)
			t.in += m.In
			t.out += m.Out
		}
		if !finite(t.in) || !finite(t.out) || !finite(t.in-t.out) {
			panic("finance: CashFlow totals overflow")
		}
		if t.peak == 0 {
			t.peak = 1
		}
		return t
	})
	def(&o.In, "In")
	def(&o.Out, "Out")
	def(&o.Net, "Net %s")
	text := moneyText(currency)
	net := func() float64 { return totals.Get().in - totals.Get().out }
	over := ui.NewSignal(pointed{})
	shown := func() (in, out float64) {
		if at := over.Get(); at.on && list.has(at.id) {
			m := list.all.Get()[list.index(at.id)]
			return m.In, m.Out
		}
		return totals.Get().in, totals.Get().out
	}
	return card(8).Children(func() {
		kit.CardHead("arrow-up-down", o.Title, func() {
			kit.Chip(func() string {
				sign := ""
				if net() > 0 {
					sign = "+"
				}
				return fmt.Sprintf(o.Net, sign+text(net()))
			}, func() s.Color { return changeInk(net()) })
		})
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			grow := drawIn(800 * time.Millisecond)
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Height(136), s.Gap(4)).Style(filled).
				Role(ui.RoleImage).Label(o.Title).Children(func() {
				list.each(func(id string, month func() FlowMonth, _ func() int) {
					ui.Column().BaseStyle(s.Gap(4), s.Padding(4, 0)).Style(share, s.Height(s.Fill), corners(), lit, eased).
						OnHover(points(over, id)).Children(func() {
						flowBars(month, func() float64 { return totals.Get().peak }, grow)
						line(func() string { return month().Label }, 0.7).Style(muted, filled, s.TextAlign(s.Center))
					})
				})
			})
			row(8, func() {
				part := func(name string, ink s.Color, value func() float64) {
					ui.Row().BaseStyle(across, s.Gap(8), s.Padding(8)).Style(share, corners(), surface).Children(func() {
						dot(ink, 10)
						word(name, 0.75).Style(muted)
						money(value, currency, 0.85).Style(bold, rest, s.TextAlign(s.End), s.SingleLine(true))
					})
				}
				part(o.In, s.Palette.Success, func() float64 { in, _ := shown(); return in })
				part(o.Out, s.Palette.Danger, func() float64 { _, out := shown(); return out })
			})
		})
	})
}

// flowBars draws a month's two bars against the peak.
func flowBars(month func() FlowMonth, peak func() float64, grow *ui.Animated) {
	now := ui.NewMemo(func() [2]float64 { return [2]float64{month().In / peak(), month().Out / peak()} })
	unitOf := ui.NewMemo(kit.Space(1))
	bars := ui.Box().Style(filled, s.Grow(1))
	bars.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		u := unitOf.Peek()
		w := min(3*u, r.W/3)
		x := r.X + r.W/2 - w - u/4
		for k, v := range now.Peek() {
			h := max(u/2, r.H*float32(v)*grow.Peek())
			ink := [...]s.Color{s.Palette.Success, s.Palette.Danger}[k]
			p.Fill(ui.Rect{X: x + float32(k)*(w+u/2), Y: r.Y + r.H - h, W: w, H: h}, ink, 0.75*u)
		}
	}))
	repaint(bars, now.Get)
	repaint(bars, unitOf.Get)
	repaint(bars, grow.Get)
}
