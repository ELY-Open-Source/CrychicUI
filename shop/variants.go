package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VariantStock is one variant, its stock and optional swatch.
type VariantStock struct {
	ID, Name string
	Stock    int
	Swatch   s.Color
}

// VariantsOptions word the groups; Stock takes the count left.
type VariantsOptions struct{ Color, Size, Stock string }

var (
	swatchBase = s.Of(middle, s.Size(36, 36), s.Padding(3))
	wordBase   = s.Of(middle, s.MinWidth(44), s.Padding(6, 12))
)

// Variants picks a swatch and size, sold-out struck; cue Select.
func Variants[C, Z ui.ListValue[VariantStock]](colors C, sizes Z, color, size *ui.Signal[string], o VariantsOptions) ui.Element {
	first, second := kit.List[VariantStock](colors), kit.List[VariantStock](sizes)
	if first == nil || second == nil || color == nil || size == nil {
		panic(badVariants)
	}
	def(&o.Color, "Color")
	def(&o.Size, "Size")
	def(&o.Stock, "%d left")
	root := ui.Column().BaseStyle(s.Gap(12)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		variantGroup(root, o.Color, first, color, o.Stock)
		variantGroup(root, o.Size, second, size, o.Stock)
	})
}

const badVariants = "shop: Variants needs options and selections or -1"

// variantGroup is a heading over one kind's buttons.
func variantGroup(root ui.Element, name string, read func() []VariantStock, selected *ui.Signal[string], left string) {
	id := func(v VariantStock) string { return v.ID }
	list := listed(read, id, fmt.Sprintf("shop: Variants %q", name), func(all []VariantStock) {
		if len(all) == 0 || selected.Get() != "" && !subset([]string{selected.Get()}, column(all, id)) {
			panic(badVariants)
		}
		for i, v := range all {
			if v.Name == "" || v.Stock < 0 || repeats(all, i, func(v VariantStock) string { return v.Name }) {
				panic(fmt.Sprintf("shop: Variants needs unique named variants with stock, got %q", v.Name))
			}
		}
	})
	chosen := func() VariantStock {
		v, _ := list.find(selected.Get())
		return v
	}
	picks := func() string { return chosen().Name }
	ui.Column().BaseStyle(s.Gap(6)).Style(filled).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
			ui.Text(name).Style(size(0.8), bold)
			when(picks, func() {
				kit.Muted(picks).ContentTransition(ui.ContentTransition{}).Style(size(0.8))
				ui.Show(func() bool { return chosen().Stock < 5 }, func() {
					kit.Chip(func() string { return fmt.Sprintf(left, chosen().Stock) }, s.Palette.Warning)
				})
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(s.Wrap(true)).FocusGroup(ui.Horizontal).Children(func() {
			list.each(func(id string, v func() VariantStock) {
				choose := func() {
					if selected.Peek() == id {
						return
					}
					selected.Set(id)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Variants", "selected", "group", name, "index", list.at(id))
				}
				ui.DynamicOn(func() bool { return v().Swatch.A > 0 }, func(swatch bool) {
					variantButton(v, swatch, left, func() bool { return selected.Get() == id }, choose)
				})
			})
		})
	})
}

// variantButton is a swatch or a word, struck when out.
func variantButton(v func() VariantStock, swatch bool, left string, on func() bool, choose func()) {
	out := func() bool { return v().Stock == 0 }
	base, corners := wordBase, round()
	if swatch {
		base, corners = swatchBase, pill
	}
	b := kit.Press(ui.ButtonBase().BaseStyle(base).Tooltip(func() string { return v().Name }).Checked(on).Disabled(out).
		Label(func() string { return fmt.Sprintf("%s (%s)", v().Name, fmt.Sprintf(left, v().Stock)) }).
		Style(kept, corners, edge, s.BorderWidth(kit.Space(0.5)), mixed(func(mix func(a, b s.Color, k float32) s.Color) s.Attr {
			return s.Of(s.Hover(s.BorderColor(mix(s.Palette.Border, s.Palette.TextMuted, 0.4))), s.Checked(s.BorderColor(s.Palette.Accent)))
		})))
	struckOut := ui.NewMemo(out)
	b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if !struckOut.Peek() {
			return
		}
		var slash ui.Path
		slash.MoveTo(r.X+r.W*0.2, r.Y+r.H*0.8).LineTo(r.X+r.W*0.8, r.Y+r.H*0.2)
		p.StrokePath(&slash, 1, s.Palette.TextMuted)
	}))
	repaint(b, struckOut.Get)
	b.OnClick(choose).Children(func() {
		if swatch {
			ui.Box().Style(whole, pill, s.Background(func() s.Color { return v().Swatch }))
			return
		}
		ui.Text(func() string { return v().Name }).Style(size(0.85), bold, kept, s.TextAlign(s.Center))
	})
}
