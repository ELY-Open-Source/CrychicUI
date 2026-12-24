package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Recently is a scrolling strip of recently viewed products.
func Recently[V ui.ListValue[Product]](label string, products V, currency string) ui.Element {
	text := fmt.Sprintf("shop: Recently %q needs products and a currency", label)
	read := kit.List[Product](products)
	if label == "" || read == nil || currency == "" {
		panic(text)
	}
	list := pictured("Recently", label, text, read, func() {})
	return ui.Column().BaseStyle(s.Gap(10)).Style(filled).Role(ui.RoleGroup).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
			glyph("history", 16).Style(muted)
			ui.Text(label).Style(bold, kept)
			kit.Chip(func() string { return fmt.Sprint(list.count()) }, s.Palette.TextMuted)
		})
		strip := ui.ScrollView().Label(label).Focusable().FocusRingOffset(-2)
		strip.Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled, round()).Children(func() {
			ui.Row().BaseStyle(topRow, s.Gap(10), s.Padding(0, 0, 4, 0)).Style(kept).Children(func() {
				stagger := kit.Stagger()
				list.each(func(_ string, p func() Product) {
					stagger(ui.Column().BaseStyle(s.Width(112), s.Gap(4)).Style(kept)).Children(func() {
						picture(func() *ui.Bitmap { return p().Image }).Style(framed(1), round())
						ui.Text(func() string { return p().Name }).Style(size(0.8), line)
						ui.Show(func() bool { return p().Reviews > 0 }, func() { stars(func() float64 { return p().Rating }, 2.5) })
						money(func() float64 { return p().Price }, currency).Style(bold, size(0.8))
					})
				})
			})
		})
	})
}

// pictured checks products with images; more checks what follows them.
func pictured(component, label, text string, read func() []Product, more func()) rows[Product] {
	return listed(read, productID, fmt.Sprintf("shop: %s %q", component, label), func(all []Product) {
		if len(all) == 0 {
			panic(text)
		}
		for i, p := range all {
			validProduct(component, p)
			if p.Image == nil || repeats(all, i, func(p Product) string { return p.Name }) {
				panic(fmt.Sprintf("shop: %s %q product %q needs an image and a unique name", component, label, p.Name))
			}
		}
		more()
	})
}
