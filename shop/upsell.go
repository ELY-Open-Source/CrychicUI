package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UpsellOptions word the add buttons, "%s" taking the product name.
type UpsellOptions struct{ Add, Added string }

var (
	upsellCard = s.Of(s.Gap(4), s.Padding(0, 0, 8, 0))
	upsellAdd  = s.Of(middle, s.Margin(6), s.Size(32, 32))
	upsellLook = s.Of(cell, s.AlignSelf(s.End), s.JustifySelf(s.End), kept, pill, solid,
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.12)}))
)

// Upsell is a row of related products; cue Pop.
func Upsell[V ui.ListValue[Product]](label string, products V, currency string, added *ui.Signal[[]string], o UpsellOptions) ui.Element {
	text := fmt.Sprintf("shop: Upsell %q needs products, a currency and one added flag each", label)
	read := kit.List[Product](products)
	if label == "" || read == nil || currency == "" || added == nil {
		panic(text)
	}
	def(&o.Add, "Add %s")
	def(&o.Added, "Added %s")
	list := pictured("Upsell", label, text, read, func() {
		if !subset(added.Get(), column(read(), productID)) {
			panic(text)
		}
	})
	root := ui.Column().BaseStyle(s.Gap(10)).Style(filled).Role(ui.RoleGroup)
	return root.Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Children(func() {
			glyph("sparkles", 16).Style(s.TextColor(s.Palette.Accent))
			ui.Text(label).Style(bold, kept)
		})
		ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, p func() Product) {
				on := func() bool { return slices.Contains(added.Get(), id) }
				stagger(ui.Column().BaseStyle(upsellCard).Style(share, round(), clipped, edge)).Children(func() {
					ui.Box().Style(single, filled).Children(func() {
						picture(func() *ui.Bitmap { return p().Image }).Style(cell, framed(1))
						name := func() string { return fmt.Sprintf(pick(on, o.Added, o.Add)(), p().Name) }
						b := kit.Press(ui.ButtonBase().BaseStyle(upsellAdd).Label(name).Tooltip(name).Checked(on).
							Disabled(func() bool { return p().Stock == 0 }).Style(upsellLook, s.When(on, done)))
						b.OnClick(func() {
							if slices.Contains(added.Peek(), id) {
								return
							}
							added.Set(append(slices.Clone(added.Peek()), id))
							root.SetChanged()
							sound.Play(sound.Pop)
							kit.Log("Upsell", "added", "index", list.at(id))
						}).Children(func() { swap(pick(on, "check", "plus"), 16).Style(hop(on, 0.8, 0)) })
					})
					ui.Text(func() string { return p().Name }).BaseStyle(s.Padding(0, 8)).Style(size(0.8), line)
					money(func() float64 { return p().Price }, currency).BaseStyle(s.Padding(0, 8)).Style(bold, size(0.85))
				})
			})
		})
	})
}
