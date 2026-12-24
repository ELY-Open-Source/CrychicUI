package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BundleOptions word the total; Off is saved from two items.
type BundleOptions struct {
	Title, Total, Save string
	Off                float64
}

var bundleRow = s.Of(row, s.Gap(10), s.Padding(6, 8))

// Bundle picks items for a bundle price; cue Toggle.
func Bundle[V ui.ListValue[Product]](items V, selected *ui.Signal[[]string], currency string, o BundleOptions) ui.Element {
	text := fmt.Sprintf("shop: Bundle needs items, one flag each, a currency and Off in [0,1), got %v", o.Off)
	read := kit.List[Product](items)
	if read == nil || selected == nil || currency == "" || !(o.Off >= 0 && o.Off < 1) {
		panic(text)
	}
	def(&o.Title, "Frequently bought together")
	def(&o.Total, "Bundle price")
	def(&o.Save, "Save %s")
	list := listed(read, productID, "shop: Bundle", func(all []Product) {
		if len(all) == 0 || !subset(selected.Get(), column(all, productID)) {
			panic(text)
		}
		for i, p := range all {
			validProduct("Bundle", p)
			if repeats(all, i, func(p Product) string { return p.Name }) {
				panic(fmt.Sprintf("shop: Bundle product %q must be unique", p.Name))
			}
		}
	})
	sum := func() float64 {
		var v float64
		for _, p := range list.all.Get() {
			if slices.Contains(selected.Get(), p.ID) {
				v += p.Price
			}
		}
		return v
	}
	off := func() float64 {
		if len(selected.Get()) < 2 {
			return 0
		}
		return o.Off
	}
	price := moneyText(currency)
	root := card(8, s.Gap(12), s.Padding(12)).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Text(o.Title).Style(bold)
		ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
			list.each(func(id string, p func() Product) {
				ui.Show(func() bool { return list.place(id)() > 0 }, func() { glyph("plus", 14).Style(muted) })
				thumb(func() *ui.Bitmap { return p().Image }, 14).Style(eased, s.Opacity(func() float32 {
					return 0.35 + 0.65*unit(slices.Contains(selected.Get(), id))
				}))
			})
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, p func() Product) {
				on := func() bool { return slices.Contains(selected.Get(), id) }
				b := kit.Press(ui.ButtonBase().BaseStyle(bundleRow).Label(func() string { return p().Name }).Checked(on).Style(filled, round(), plain))
				kit.OnClick(b, sound.Toggle, func() {
					selected.Set(flip(selected.Peek(), id))
					root.SetChanged()
					kit.Log("Bundle", "toggled", "index", list.at(id), "selected", slices.Contains(selected.Peek(), id))
				})
				stagger(b).Children(func() {
					checkbox(on)
					ui.Text(func() string { return p().Name }).Style(size(0.85), rest, s.SingleLine(true))
					money(func() float64 { return p().Price }, currency).Style(size(0.85), kept)
				})
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8), s.Padding(10, 0, 0, 0)).Style(filled, above).Children(func() {
			ui.Text(o.Total).Style(bold, rest)
			ui.Show(func() bool { return off() > 0 }, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Save, price(sum()*off())) }, s.Palette.Success)
				money(sum, currency).Style(size(0.8), struck, kept)
			})
			money(func() float64 { return sum() * (1 - off()) }, currency).Style(bold, size(1.05), kept)
		})
	})
}

// flip adds or removes an ID in a new list.
func flip(ids []string, id string) []string {
	if i := slices.Index(ids, id); i >= 0 {
		return slices.Delete(slices.Clone(ids), i, i+1)
	}
	return append(slices.Clone(ids), id)
}
