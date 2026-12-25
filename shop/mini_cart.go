package shop

import (
	"fmt"
	"math/big"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniCartOptions word the popover; Each takes quantity and price.
type MiniCartOptions struct{ Cart, Empty, Subtotal, Each, More string }

var (
	bagBase  = s.Of(middle, s.Size(44, 44))
	bagLook  = s.Of(kept, pill, s.Background(s.Palette.Surface), s.Hover(s.Background(s.Palette.SurfaceHover)))
	bagCount = s.Of(s.MinWidth(18), s.Padding(1, 4))
	bagBadge = s.Of(cell, hug, s.JustifySelf(s.End), pill, bold, s.TextAlign(s.Center), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// MiniCart is a counted bag opening the cart; cue Open.
func MiniCart[V ui.ListValue[CartItem]](items V, currency string, open *ui.Signal[bool], o MiniCartOptions) ui.Element {
	read := kit.List[CartItem](items)
	if read == nil || open == nil || currency == "" {
		panic("shop: MiniCart needs a currency and open state")
	}
	def(&o.Cart, "Cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Each, "%d × %s")
	def(&o.More, "99+")
	list := listed(read, cartID, fmt.Sprintf("shop: MiniCart %q", o.Cart), func(all []CartItem) {
		for i, item := range all {
			validProduct("MiniCart", item.Product)
			if item.Quantity <= 0 || item.Quantity > item.Product.Stock ||
				repeats(all, i, func(it CartItem) string { return it.Product.Name }) {
				panic(fmt.Sprintf("shop: MiniCart %q needs a unique line with a quantity within stock", item.Product.Name))
			}
		}
	})
	count := func() *big.Int { return quantity(list.all.Get()) }
	root := ui.Box().Style(hug)
	return root.Children(func() {
		b := kit.Press(ui.ButtonBase().BaseStyle(bagBase).Label(o.Cart).Tooltip(o.Cart).
			Style(bagLook, s.When(open, s.Background(s.Palette.SurfaceHover))))
		b.OnClick(toggle(root, "MiniCart", open)).Children(func() {
			ui.Box().Style(single, s.Rows(s.Tracks(s.Fr(1))), whole).Children(func() {
				glyph("shopping-bag", 18).Style(cell, s.AlignSelf(s.Center), s.JustifySelf(s.Center))
				ui.Show(func() bool { return !list.none() }, func() {
					badge := kit.Numeric(func() string {
						if n := count(); n.Cmp(big.NewInt(99)) <= 0 {
							return n.String()
						}
						return o.More
					})
					kit.Arrive(badge.BaseStyle(bagCount).Style(bagBadge, size(0.65)), kit.From{Scale: 0.5, Fade: 1}, 0)
				})
			})
		})
		ui.PopoverBase(b, dismissed(root, "MiniCart", open), func(p ui.Element) {
			panel(p.Label(o.Cart), -4, s.Width(304), s.Gap(8), s.Padding(12))
			miniCartPanel(list, currency, o)
		})
	})
}

// miniCartPanel lists the cart's lines over their subtotal.
func miniCartPanel(list rows[CartItem], currency string, o MiniCartOptions) {
	price := moneyText(currency)
	ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
		ui.Text(o.Cart).Style(bold, rest)
		kit.Chip(func() string { return quantity(list.all.Get()).String() }, s.Palette.Accent)
	})
	ui.Show(list.none, func() {
		ui.Column().BaseStyle(s.Gap(8), s.Align(s.Center), s.Padding(16, 0)).Style(filled, muted).Children(func() {
			glyph("shopping-bag", 24)
			ui.Text(o.Empty).Style(size(0.85), kept)
		})
	}, func() {
		reading(o.Cart, s.MaxHeight(288), s.Gap(8)).AutoFocus().Children(func() {
			stagger := kit.Stagger()
			list.each(func(_ string, item func() CartItem) {
				stagger(ui.Row().BaseStyle(row, s.Gap(10)).Style(filled, kept)).Children(func() {
					thumb(func() *ui.Bitmap { return item().Product.Image }, 10)
					ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
						ui.Text(func() string { return item().Product.Name }).Style(size(0.85), line)
						kit.Muted(func() string { return fmt.Sprintf(o.Each, item().Quantity, price(item().Product.Price)) }).Style(size(0.75))
					})
					money(func() float64 { return item().sum() }, currency).Style(size(0.85), bold, kept)
				})
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8), s.Padding(8, 0, 0, 0)).Style(filled, above).Children(func() {
			ui.Text(o.Subtotal).Style(bold, rest)
			money(func() float64 { return total(list.all.Get()) }, currency).Style(bold, kept)
		})
	})
}
