package finance

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TickerItem is one quoted symbol.
type TickerItem struct {
	ID, Symbol string
	Price      float64
	Change     float64
}

// TickerOptions add an optional company name.
type TickerOptions struct{ Name string }

// Ticker shows a quote that flashes as the price moves.
func Ticker[P, C ui.FloatValue](symbol string, price P, change C, currency string, o TickerOptions) ui.Element {
	readPrice, readChange := num(price), num(change)
	now := checked(func() (v struct{ price, change float64 }) {
		v.price, v.change = readPrice(), readChange()
		if symbol == "" || v.price < 0 || !finite(v.price) || !finite(v.change) || currency == "" {
			panic(fmt.Sprintf("finance: Ticker %q needs a finite price and change and a currency", symbol))
		}
		return v
	})
	quote := func() float64 { return now.Get().price }
	up := ui.NewSignal(true)
	flash := flashing(quote, 300*time.Millisecond, func(v, prev float64) { up.Set(v > prev) })
	root := kit.Card().BaseStyle(across, s.Gap(12), s.Padding(12)).Role(ui.RoleGroup).Label(symbol).
		Style(filled, eased,
			s.When(func() bool { return flash.Get() && up.Get() }, s.Background(s.Palette.Success.Alpha(0.16))),
			s.When(func() bool { return flash.Get() && !up.Get() }, s.Background(s.Palette.Danger.Alpha(0.16))))
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		symbolTile(always(symbol))
		stack(2, func() {
			ui.Text(symbol).Style(bold, filled, s.MinWidth(0), s.SingleLine(true))
			if o.Name != "" {
				line(o.Name, 0.75).Style(muted, filled)
			}
		})
		ui.Column().BaseStyle(s.Align(s.End), s.Gap(4)).Style(kept).Children(func() {
			money(quote, currency, 1.1).Style(bold)
			changePill(func() float64 { return now.Get().change })
		})
	})
}
