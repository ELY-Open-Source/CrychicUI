package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CompareSpec is one specification row across products.
type CompareSpec struct {
	ID, Name string
	// Values stand in the products' order.
	Values []string
}

var (
	compareHead = s.Of(topRow, s.Gap(12), s.Padding(12))
	compareRow  = s.Of(topRow, s.Gap(12), s.Padding(8, 12))
)

// Compare shows products side by side; differing specs are bold.
func Compare[P ui.ListValue[Product], S ui.ListValue[CompareSpec]](products P, specs S, currency string) ui.Element {
	read, lines := kit.List[Product](products), kit.List[CompareSpec](specs)
	few := func(n int) {
		if n < 2 || n > 3 || currency == "" {
			panic(fmt.Sprintf("shop: Compare needs two or three products and a currency, got %d", n))
		}
	}
	if read == nil {
		few(0)
	}
	if lines == nil {
		lines = always[[]CompareSpec](nil)
	}
	list := listed(read, productID, "shop: Compare", func(all []Product) {
		few(len(all))
		for _, p := range all {
			validProduct("Compare", p)
		}
	})
	table := listed(lines, func(sp CompareSpec) string { return sp.ID }, "shop: Compare", func(all []CompareSpec) {
		for _, sp := range all {
			if sp.Name == "" || len(sp.Values) != list.count() {
				panic(fmt.Sprintf("shop: Compare spec %q needs one value per product", sp.Name))
			}
		}
	})
	root := card(8, s.Padding(0, 0, 8, 0)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(compareHead).Style(filled, below).Children(func() {
			ui.Box().BaseStyle(s.Width(88)).Style(kept)
			list.each(func(id string, p func() Product) {
				compareProduct(p, currency, func() bool {
					for _, other := range list.all.Get() {
						if other.ID != id && other.Price <= p().Price {
							return false
						}
					}
					return true
				})
			})
		})
		stagger := kit.Stagger()
		table.each(func(id string, sp func() CompareSpec) {
			same := func() bool {
				v := sp().Values
				return !slices.ContainsFunc(v, func(x string) bool { return x != v[0] })
			}
			back := func() float32 { return 0.6 * unit(table.place(id)()%2 == 0) }
			line := ui.Row().BaseStyle(compareRow).Style(filled, s.Background(func() s.Color { return s.Palette.Surface.Alpha(back()) }))
			stagger(line).Children(func() {
				kit.Muted(func() string { return sp().Name }).BaseStyle(s.Width(88)).Style(size(0.8), kept)
				list.each(func(product string, _ func() Product) {
					place := list.place(product)
					ui.Text(func() string {
						if i := place(); i >= 0 && i < len(sp().Values) {
							return sp().Values[i]
						}
						return "" // its column is leaving
					}).Style(size(0.85), share, bold, s.When(same, muted, s.FontWeight(s.Regular)))
				})
			})
		})
	})
}

// compareProduct heads a column; the one cheapest price is green.
func compareProduct(p func() Product, currency string, cheapest func() bool) {
	ui.Column().BaseStyle(s.Gap(4)).Style(share).Children(func() {
		img := func() *ui.Bitmap { return p().Image }
		ui.Show(func() bool { return img() != nil }, func() { picture(img).Style(framed(1.3), round()) })
		brand := func() string { return p().Brand }
		when(brand, func() { kit.Muted(brand).Style(size(0.7), line) })
		ui.Text(func() string { return p().Name }).Style(bold, size(0.9), filled)
		ui.Show(func() bool { return p().Reviews > 0 }, func() {
			ui.Row().BaseStyle(row, s.Gap(4)).Children(func() {
				stars(func() float64 { return p().Rating }, 2.5)
				kit.Numeric(func() string { return fmt.Sprintf("(%d)", p().Reviews) }).Style(size(0.7), muted, kept)
			})
		})
		money(func() float64 { return p().Price }, currency).Style(bold, s.TextColor(pick(cheapest, s.Palette.Success, s.Palette.Text)))
	})
}
