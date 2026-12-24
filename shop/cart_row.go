package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CartRowOptions word the row's controls; Each takes the unit price.
type CartRowOptions struct{ Decrease, Increase, Remove, Each string }

var (
	cartRowBase = s.Of(row, s.Gap(12), s.Padding(10))
	collapses   = s.Of(ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true}), s.Exit(s.Collapse(true)))
	trashLook   = s.Of(kept, pill, muted, s.Background(s.Palette.Danger.Alpha(0)),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)))
)

// CartRow edits a line's quantity or collapses out; cue Delete.
func CartRow(item *ui.Signal[CartItem], currency string, onRemove func(), o CartRowOptions) ui.Element {
	if item == nil || onRemove == nil {
		panic("shop: CartRow needs an item and state")
	}
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	def(&o.Remove, "Remove")
	def(&o.Each, "%s each")
	now := valid(item.Get, func(it CartItem) {
		validProduct("CartRow", it.Product)
		if it.Product.Image == nil || it.Quantity <= 0 || it.Quantity > it.Product.Stock {
			panic(fmt.Sprintf("shop: CartRow %q needs an image and a quantity within stock", it.Product.Name))
		}
	})
	price := moneyText(currency)
	name := func() string { return now().Product.Name }
	root := kit.Card().BaseStyle(cartRowBase).Style(filled, collapses).Role(ui.RoleGroup).Label(name)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		square(func() *ui.Bitmap { return now().Product.Image }, 14)
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			brand := func() string { return now().Product.Brand }
			when(brand, func() { kit.Muted(brand).Style(size(0.7), bold) })
			ui.Text(name).Style(bold, size(0.9), line)
			kit.Muted(func() string { return fmt.Sprintf(o.Each, price(now().Product.Price)) }).Style(size(0.75))
		})
		stepper(func() int { return now().Quantity }, func() int { return now().Product.Stock }, o.Decrease, o.Increase, func(by int) {
			it := item.Peek()
			it.Quantity += by
			item.Set(it)
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("CartRow", "quantity", "value", it.Quantity)
		})
		money(func() float64 { return now().sum() }, currency).BaseStyle(s.MinWidth(80)).Style(bold, s.TextAlign(s.End))
		remove := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Size(32, 32)).Label(o.Remove).Tooltip(o.Remove).Style(trashLook))
		kit.OnClick(remove, sound.Delete, func() {
			kit.Log("CartRow", "removed")
			onRemove()
		}).Children(func() { glyph("trash-2", 16) })
	})
}
