package finance

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Coin is one wallet asset; Name is optional.
type Coin struct {
	ID, Symbol, Name string
	Amount           float64
	Value            float64
}

// WalletOptions word the card; SendFor names each send button.
type WalletOptions struct{ Title, Send, SendFor, Sent string }

var sendLook = s.Of(kept, pill, outlined, s.TextColor(s.Palette.Text), s.Background(s.Palette.Accent.Alpha(0)),
	s.Hover(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)))

// Wallet lists coins; sent holds an ID; cue Send.
func Wallet[V ui.ListValue[Coin]](coins V, currency string, sent *ui.Signal[string], o WalletOptions) ui.Element {
	const short = "finance: Wallet needs coins, a currency and send state"
	if currency == "" || sent == nil {
		panic(short)
	}
	def(&o.Title, "Wallet")
	symbol := func(c Coin) string { return c.Symbol }
	list := listed(coins, func(c Coin) string { return c.ID }, fmt.Sprintf("finance: Wallet %q", o.Title), func(all []Coin) {
		if len(all) == 0 {
			panic(short)
		}
		for i, coin := range all {
			if coin.ID == "" || coin.Symbol == "" || coin.Amount < 0 || coin.Value < 0 || !finite(coin.Amount) || !finite(coin.Value) || twins(all, i, symbol) {
				panic(fmt.Sprintf("finance: Wallet coin %q needs a unique symbol and amounts of zero or more", coin.Symbol))
			}
		}
	})
	sum := checked(func() float64 {
		if at := sent.Get(); at != "" && !list.has(at) {
			panic(short)
		}
		v := list.sum(func(c Coin) float64 { return c.Value })
		if !finite(v) {
			panic("finance: Wallet total overflows")
		}
		return v
	})
	def(&o.Send, "Send")
	def(&o.SendFor, "Send %s")
	def(&o.Sent, "Sent")
	root := card(8)
	send := func(id string) {
		if sent.Peek() != id {
			sent.Set(id)
			root.SetChanged()
		}
		sound.Play(sound.Send)
		kit.Log("Wallet", "sent", "index", list.index(id))
	}
	return root.Children(func() {
		kit.CardHead("wallet", o.Title, func() { money(sum.Get, currency, 1).Style(bold, kept) })
		ui.Column().BaseStyle(listBase).Style(filled).Children(func() {
			arrive := kit.Stagger()
			list.each(func(id string, coin func() Coin, at func() int) {
				arrive(entry(list.notLast(at))).Children(func() {
					symbolTile(func() string { return coin().Symbol })
					stack(2, func() {
						line(func() string { return coin().Symbol }, 0.9).Style(bold, filled)
						optional(func() string { return coin().Name }, 0.75)
					})
					ui.Column().BaseStyle(s.Align(s.End), s.Gap(2)).Style(kept).Children(func() {
						money(func() float64 { return coin().Value }, currency, 0.85).Style(bold, kept)
						figure(func() string { return strconv.FormatFloat(coin().Amount, 'f', -1, 64) + " " + coin().Symbol }, 0.75).Style(muted)
					})
					ui.Show(func() bool { return sent.Get() == id }, func() {
						kit.Arrive(kit.Chip(o.Sent, s.Palette.Success), popping, 0)
					})
					kit.Press(ui.ButtonBase().BaseStyle(across, centered, s.Size(32)).Style(sendLook)).
						Label(func() string { return fmt.Sprintf(o.SendFor, coin().Symbol) }).Tooltip(o.Send).
						OnClick(func() { send(id) }).Children(func() { glyph("send", 14) })
				})
			})
		})
	})
}
