package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stock is a SKU, a name, a count and capacity.
type Stock struct {
	SKU, Name  string
	Count, Max int
}

// InventoryOptions tune an Inventory.
type InventoryOptions struct {
	// Low turns bars red; zero gives 0.2.
	Low float64
	// Of takes the count and capacity.
	Of string
}

// Inventory shows SKU rows with stock bars colored by level.
func Inventory[V ui.ListValue[Stock]](label string, stock V, o InventoryOptions) ui.Element {
	name := who("Inventory", label)
	bad := name + " needs stock and Low below 0.5"
	if label == "" || !finite64(o.Low) || o.Low < 0 || o.Low >= 0.5 {
		panic(bad)
	}
	sku := func(st Stock) string { return st.SKU }
	f := follow(name, bad, stock, sku, func(all []Stock) {
		for _, st := range all {
			if st.Max <= 0 || st.Count < 0 || st.Count > st.Max {
				panic(name + " counts need 0 to a positive Max")
			}
		}
		unique("Inventory", label, all, sku)
	})
	if len(ui.Untrack(f.all)) == 0 {
		panic(bad)
	}
	if o.Low == 0 {
		o.Low = 0.2
	}
	def(&o.Of, "%d / %d")
	return ruledFrame(label).Children(func() {
		f.each(func(id string, now func() Stock) {
			frac := func() float64 {
				if st := now(); st.Max > 0 {
					return float64(st.Count) / float64(st.Max)
				}
				return 0
			}
			title := func() string { return now().Name }
			ui.Row().BaseStyle(rowBase, s.Padding(8, 12)).Style(filled, tinting).Children(func() {
				kit.Muted(id).Style(s.FontFeatures("tnum"), s.Width(kit.Space(24)), kept, single)
				ui.Text(title).Style(restLine)
				ui.Row().Style(s.Width(kit.Space(36)), kept).Children(func() {
					bar(title, frac, func() s.Color {
						switch at := frac(); {
						case at <= o.Low:
							return s.Palette.Danger
						case at <= 2*o.Low:
							return s.Palette.Warning
						}
						return s.Palette.Success
					})
				})
				kit.Numeric(func() string { return fmt.Sprintf(o.Of, now().Count, now().Max) }).Style(s.Width(kit.Space(16)), kept, s.TextAlign(s.End))
			})
		})
	})
}
