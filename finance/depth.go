package finance

import (
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DepthOptions word the chart.
type DepthOptions struct{ Title, Bids, Asks string }

// depthData is both sides walking outward, with running sums.
type depthData struct {
	bids, asks     []BookLevel
	bidSum, askSum []float64
	lo, hi, peak   float64
}

// Depth charts cumulative bids and asks as meeting steps.
func Depth[B, A ui.ListValue[BookLevel]](bids B, asks A, currency string, o DepthOptions) ui.Element {
	if currency == "" {
		panic("finance: Depth needs a currency")
	}
	book := sides("Depth", bids, asks)
	cum := func(levels []BookLevel) []float64 {
		sums, total := make([]float64, len(levels)), 0.0
		for i, l := range levels {
			total += l.Amount
			if !finite(total) {
				panic("finance: Depth total overflows")
			}
			sums[i] = total
		}
		return sums
	}
	now := checked(func() depthData {
		b := book.Get()
		// Asks ascending, so both sides walk outward.
		out := slices.Clone(b.asks)
		slices.Reverse(out)
		d := depthData{bids: b.bids, asks: out, bidSum: cum(b.bids), askSum: cum(out)}
		d.lo, d.hi = b.bids[len(b.bids)-1].Price, out[len(out)-1].Price
		d.peak = max(d.bidSum[len(d.bidSum)-1], d.askSum[len(d.askSum)-1])
		return d
	})
	def(&o.Title, "Market depth")
	def(&o.Bids, "Bids")
	def(&o.Asks, "Asks")
	text := moneyText(currency)
	return card(8).Children(func() {
		kit.CardHead("chart-line", o.Title, func() {
			kit.Chip(o.Bids, s.Palette.Success)
			kit.Chip(o.Asks, s.Palette.Danger)
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled).Children(func() {
			depthChart(now).Label(o.Title)
			row(0, func() {
				ui.Text(func() string { return text(now.Get().lo) }).Style(rem(0.7), muted, s.Grow(1), s.Basis(0))
				ui.Text(func() string { return text(now.Get().lo/2 + now.Get().hi/2) }).
					Style(rem(0.75), bold, s.Grow(1), s.Basis(0), s.TextAlign(s.Center))
				ui.Text(func() string { return text(now.Get().hi) }).Style(rem(0.7), muted, s.Grow(1), s.Basis(0), s.TextAlign(s.End))
			})
		})
	})
}

func depthChart(now *ui.Memo[depthData]) ui.Element {
	chart := ui.Box().BaseStyle(s.Height(144)).Style(filled).Role(ui.RoleImage)
	grow := drawIn(700 * time.Millisecond)
	repaint(chart, now.Get)
	repaint(chart, grow.Get)
	return chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		d, k := now.Peek(), grow.Peek()
		x := func(price float64) float32 { return r.X + r.W*float32((price-d.lo)/(d.hi-d.lo)) }
		y := func(sum float64) float32 { return r.Y + r.H - r.H*0.92*float32(sum/d.peak)*k }
		side := func(levels []BookLevel, sums []float64, ink s.Color, end float32) {
			var area ui.Path
			area.MoveTo(x(levels[0].Price), r.Y+r.H)
			for i, l := range levels {
				if i > 0 {
					area.LineTo(x(l.Price), y(sums[i-1]))
				}
				area.LineTo(x(l.Price), y(sums[i]))
			}
			area.LineTo(end, y(sums[len(sums)-1])).LineTo(end, r.Y+r.H).Close()
			p.FillPath(&area, ink.Alpha(0.18))
			p.StrokePath(&area, r.H/90, ink)
		}
		side(d.bids, d.bidSum, s.Palette.Success, r.X)
		side(d.asks, d.askSum, s.Palette.Danger, r.X+r.W)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, s.Palette.Border, 0)
	}))
}
