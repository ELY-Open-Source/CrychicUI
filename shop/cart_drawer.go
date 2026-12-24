package shop

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartDrawerOptions word the drawer.
type CartDrawerOptions struct {
	Title, Empty, Subtotal, Checkout, Note string
}

var (
	drawerRow = s.Of(row, s.Gap(10), s.Padding(4))
	emptyBase = s.Of(s.Gap(6), s.Align(s.Center), s.Padding(20))
	nudged    = s.Of(eased, s.GroupHover(s.X(4)))
)

// CartDrawer shows cart items, the subtotal and checkout; cue Open.
func CartDrawer[V ui.ListValue[CartItem]](items V, currency string, onCheckout func(), o CartDrawerOptions) ui.Element {
	read := kit.List[CartItem](items)
	if read == nil || onCheckout == nil || currency == "" {
		panic("shop: CartDrawer needs a currency and checkout state")
	}
	def(&o.Title, "Your cart")
	def(&o.Empty, "Your cart is empty")
	def(&o.Subtotal, "Subtotal")
	def(&o.Checkout, "Checkout")
	def(&o.Note, "Shipping and taxes are added at checkout")
	list := listed(read, cartID, fmt.Sprintf("shop: CartDrawer %q", o.Title), func(all []CartItem) {
		for _, item := range all {
			validProduct("CartDrawer", item.Product)
			if item.Quantity <= 0 || item.Quantity > item.Product.Stock {
				panic(fmt.Sprintf("shop: CartDrawer %q needs a quantity within stock", item.Product.Name))
			}
		}
	})
	root := kit.Card().Style(filled).Role(ui.RoleDialog).Label(o.Title)
	return kit.Arrive(root, kit.From{X: 16, Fade: 1}, 0).Children(func() {
		kit.CardHead("shopping-bag", o.Title, func() {
			kit.Chip(func() string { return quantity(list.all.Get()).String() }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Gap(4), s.Padding(8)).Style(filled).Children(func() {
			ui.Show(list.none, func() {
				ui.Column().BaseStyle(emptyBase).Style(filled, kit.Enter).Children(func() {
					glyph("shopping-bag", 22).Style(muted)
					kit.Muted(o.Empty).Style(size(0.85))
				})
			})
			stagger := kit.Stagger()
			list.each(func(_ string, item func() CartItem) {
				stagger(ui.Row().BaseStyle(drawerRow).Style(filled)).Children(func() { drawerLine(item, currency) })
			})
		})
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled, above, s.Background(s.Palette.Surface)).Children(func() {
			ui.Row().Style(filled).Children(func() {
				ui.Text(o.Subtotal).Style(bold, s.Grow(1))
				money(func() float64 { return total(list.all.Get()) }, currency).Style(bold, size(1.05))
			})
			kit.Muted(o.Note).Style(size(0.75))
			send := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(8, 12)).Label(o.Checkout).Disabled(list.none).Group().
				Style(filled, round(), solid))
			kit.OnClick(send, sound.Open, func() {
				kit.Log("CartDrawer", "checkout", "items", len(list.all.Peek()))
				onCheckout()
			}).Children(func() {
				ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
					ui.Text(o.Checkout).Style(bold, kept)
					glyph("arrow-right", 14).Style(nudged)
				})
			})
		})
	})
}

// drawerLine is an item's image, name, count and sum.
func drawerLine(item func() CartItem, currency string) {
	img := func() *ui.Bitmap { return item().Product.Image }
	ui.Show(func() bool { return img() != nil }, func() { square(img, 12) })
	ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
		ui.Text(func() string { return item().Product.Name }).Style(size(0.85), bold, line)
		ui.Row().BaseStyle(row, s.Gap(4)).Children(func() {
			kit.Numeric(func() string { return strconv.Itoa(item().Quantity) + " ×" }).Style(size(0.75), muted)
			money(func() float64 { return item().Product.Price }, currency).Style(size(0.75), muted)
		})
	})
	money(func() float64 { return item().sum() }, currency).Style(size(0.85), bold)
}

// quantity counts wide, as quantities may sum past int.
func quantity(items []CartItem) *big.Int {
	n := new(big.Int)
	for _, it := range items {
		n.Add(n, big.NewInt(int64(it.Quantity)))
	}
	return n
}

func total(items []CartItem) float64 {
	var v float64
	for _, it := range items {
		v += it.sum()
	}
	return v
}
