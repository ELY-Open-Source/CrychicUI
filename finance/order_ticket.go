package finance

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderTicketOptions word the ticket.
type OrderTicketOptions struct{ Title, Quantity, Decrease, Increase, Buy, Sell, Price, Total string }

// OrderTicket sets a quantity, then buys or sells; cue Success.
func OrderTicket[V ui.FloatValue](quantity *ui.Signal[int], price V, currency string, onBuy, onSell func(), o OrderTicketOptions) ui.Element {
	read := num(price)
	cost := checked(func() float64 {
		v := read()
		if quantity == nil || quantity.Get() < 1 || v <= 0 || !finite(v) || currency == "" || !finite(v*float64(quantity.Get())) {
			panic(fmt.Sprintf("finance: OrderTicket needs a quantity of one or more and a positive price, got %v", v))
		}
		return v
	})
	if onBuy == nil {
		panic("finance: OrderTicket requires non-nil onBuy")
	}
	if onSell == nil {
		panic("finance: OrderTicket requires non-nil onSell")
	}
	def(&o.Title, "Place order")
	def(&o.Quantity, "Quantity")
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	def(&o.Buy, "Buy")
	def(&o.Sell, "Sell")
	def(&o.Price, "Market price")
	def(&o.Total, "Estimated total")
	root := card(8)
	can := func(by int) bool {
		n := quantity.Get()
		return by < 0 && n > 1 || by > 0 && n < math.MaxInt && finite(cost.Get()*float64(n+1))
	}
	part := func(label string, body func()) {
		row(8, func() {
			ui.Text(label).Style(muted, rem(0.85), rest)
			body()
		})
	}
	return root.Children(func() {
		kit.CardHead("arrow-left-right", o.Title, nil)
		ui.Column().BaseStyle(bodyBase).Style(filled).Children(func() {
			part(o.Quantity, func() {
				ui.Row().BaseStyle(across).Style(kept, pill, outlined).Role(ui.RoleGroup).Label(o.Quantity).Children(func() {
					counter(quantity.Get, 32, o.Decrease, o.Increase, can, func(by int) {
						quantity.Set(quantity.Peek() + by)
						root.SetChanged()
						sound.Play(sound.Tick)
						kit.Log("OrderTicket", "quantity", "value", quantity.Peek())
					})
				})
			})
			part(o.Price, func() { money(cost.Get, currency, 0.9).Style(kept) })
			ui.Row().BaseStyle(across, s.Gap(8), s.PaddingTop(10)).Style(filled, above).Children(func() {
				ui.Text(o.Total).Style(bold, rest)
				money(func() float64 { return cost.Get() * float64(quantity.Get()) }, currency, 1.15).Style(bold, kept)
			})
			row(8, func() {
				trade(o.Buy, "arrow-up-right", s.Palette.Success, func() {
					sound.Play(sound.Success)
					kit.Log("OrderTicket", "buy", "quantity", quantity.Peek())
					onBuy()
				})
				trade(o.Sell, "arrow-down-right", s.Palette.Danger, func() {
					sound.Play(sound.Success)
					kit.Log("OrderTicket", "sell", "quantity", quantity.Peek())
					onSell()
				})
			})
		})
	})
}

// trade is a filled button, darker on hover.
func trade(name, mark string, ink s.Color, act func()) {
	over := blend(ink, s.Palette.Text, 0.15)
	kit.Press(ui.ButtonBase().BaseStyle(across, centered, s.Gap(6), s.Padding(8, 12)).
		Style(s.Grow(1), s.Basis(0), corners(), s.TextColor(s.Palette.AccentText), s.Background(ink),
			s.Dynamic(func() s.Attr { return s.Hover(s.Background(over())) }))).
		Label(name).OnClick(act).Children(func() {
		glyph(mark, 16)
		ui.Text(name).Style(bold, kept)
	})
}
