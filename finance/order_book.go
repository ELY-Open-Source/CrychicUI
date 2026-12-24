package finance

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookLevel is one order book price and amount.
type BookLevel struct {
	Price, Amount float64
}

// OrderBookOptions word the book; Spread takes the gap.
type OrderBookOptions struct{ Title, Bids, Asks, Price, Amount, Spread string }

// ladder is a checked book, each side descending.
type ladder struct{ bids, asks []BookLevel }

// sides validates a book and sorts each side descending.
func sides[B, A ui.ListValue[BookLevel]](component string, bids B, asks A) *ui.Memo[ladder] {
	readBids, readAsks := kit.List[BookLevel](bids), kit.List[BookLevel](asks)
	return checked(func() ladder {
		var b ladder
		if readBids != nil && readAsks != nil {
			b = ladder{readBids(), readAsks()}
		}
		if len(b.bids) == 0 || len(b.asks) == 0 {
			panic(fmt.Sprintf("finance: %s needs bids and asks", component))
		}
		for _, l := range slices.Concat(b.bids, b.asks) {
			if l.Price <= 0 || l.Amount <= 0 || !finite(l.Price) || !finite(l.Amount) {
				panic(fmt.Sprintf("finance: %s level at %v needs a positive price and amount", component, l.Price))
			}
		}
		down := func(a, b BookLevel) int { return cmp.Compare(b.Price, a.Price) }
		b.bids, b.asks = slices.SortedFunc(slices.Values(b.bids), down), slices.SortedFunc(slices.Values(b.asks), down)
		if best := b.asks[len(b.asks)-1].Price; b.bids[0].Price >= best {
			panic(fmt.Sprintf("finance: %s is crossed: best bid %v meets best ask %v", component, b.bids[0].Price, best))
		}
		return b
	})
}

// bestAsk is the lowest ask.
func (b ladder) bestAsk() float64 { return b.asks[len(b.asks)-1].Price }

// OrderBook shows asks over bids with depth; changed rows flash.
func OrderBook[B, A ui.ListValue[BookLevel]](bids B, asks A, currency string, o OrderBookOptions) ui.Element {
	if currency == "" {
		panic("finance: OrderBook needs a currency")
	}
	book := sides("OrderBook", bids, asks)
	def(&o.Title, "Order book")
	def(&o.Bids, "Bids")
	def(&o.Asks, "Asks")
	def(&o.Price, "Price")
	def(&o.Amount, "Amount")
	def(&o.Spread, "Spread %s")
	peak := ui.NewMemo(func() float64 {
		most := 0.0
		for _, l := range slices.Concat(book.Get().bids, book.Get().asks) {
			most = max(most, l.Amount)
		}
		return most
	})
	text := moneyText(currency)
	return card(8).Children(func() {
		kit.CardHead("chart-no-axes-column", o.Title, func() {
			kit.Chip(o.Bids, s.Palette.Success)
			kit.Chip(o.Asks, s.Palette.Danger)
		})
		ui.Row().BaseStyle(across, s.Padding(8, 12, 4, 12)).Style(filled).Children(func() {
			ui.Text(o.Price).Style(rem(0.7), muted, bold, s.Grow(1))
			word(o.Amount, 0.7).Style(muted, bold)
		})
		arrive := kit.Stagger()
		rungs := func(side func() []BookLevel, ink s.Color) {
			// A rung is a rank, flashing as its level changes.
			ui.For(func() []int {
				ranks := make([]int, len(side()))
				for i := range ranks {
					ranks[i] = i
				}
				return ranks
			}, func(i int) int { return i }, func(i int) {
				var last BookLevel
				bookRow(arrive, func() BookLevel {
					if all := side(); i < len(all) {
						last = all[i]
					}
					return last
				}, peak.Get, currency, ink)
			})
		}
		rungs(func() []BookLevel { return book.Get().asks }, s.Palette.Danger)
		ui.Row().BaseStyle(noteBase).Style(filled, surface, s.BorderWidth(1, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			money(func() float64 { return book.Get().bids[0].Price/2 + book.Get().bestAsk()/2 }, currency, 1).Style(bold, rest)
			word(func() string { return fmt.Sprintf(o.Spread, text(book.Get().bestAsk()-book.Get().bids[0].Price)) }, 0.75).Style(muted)
		})
		rungs(func() []BookLevel { return book.Get().bids }, s.Palette.Success)
		ui.Box().BaseStyle(s.Height(4))
	})
}

// bookRow is a level over its depth bar.
func bookRow(arrive func(ui.Element) ui.Element, level func() BookLevel, peak func() float64, currency string, ink s.Color) {
	flash := flashing(level, 400*time.Millisecond, nil)
	bar := ui.Row().BaseStyle(across, s.Gap(8), s.Padding(4, 12)).Style(filled, eased,
		s.Background(func() s.Color { return ink.Alpha(0.22 * unit(flash.Get())) }))
	depth := ui.AnimateTo(func() float32 { return float32(level().Amount / peak()) }, ui.Smooth)
	bar.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		w := r.W * depth.Peek()
		p.Fill(ui.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}, ink.Alpha(0.12), 0)
	}))
	repaint(bar, depth.Get)
	arrive(bar).Children(func() {
		money(func() float64 { return level().Price }, currency, 0.8).Style(s.TextColor(ink), rest)
		figure(func() string { return strconv.FormatFloat(level().Amount, 'f', -1, 64) }, 0.8)
	})
}

// flashing is true for a while after read's value changes.
func flashing[T comparable](read func() T, d time.Duration, moved func(v, prev T)) *ui.Signal[bool] {
	c, on, stop, seen := ui.Current(), ui.NewSignal(false), func() {}, false
	ui.OnCleanup(func() { stop() })
	ui.Watch(read, func(v, prev T) {
		if !seen {
			seen = true
			return
		}
		if moved != nil {
			moved(v, prev)
		}
		on.Set(true)
		stop()
		stop = c.After(d, func() { on.Set(false) })
	})
	return on
}
