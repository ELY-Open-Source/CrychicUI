package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductPriceOptions word savings: Save the percent, Saving the amount.
type ProductPriceOptions struct{ Save, Saving string }

// ProductPrice shows a price, the struck old price, the saving.
func ProductPrice[C, O ui.FloatValue](current C, old O, currency string, o ProductPriceOptions) ui.Element {
	const text = "shop: ProductPrice needs old 0 or at least current, got %v and %v"
	now, before := num(current), num(old)
	if now == nil || before == nil {
		panic(fmt.Sprintf(text, any(current), any(old)))
	}
	def(&o.Save, "%d%% off")
	def(&o.Saving, "You save %s")
	type prices struct{ now, old float64 }
	at := valid(func() prices { return prices{now(), before()} }, func(v prices) {
		if v.now < 0 || v.old != 0 && v.old < v.now || !finite(v.now) || !finite(v.old) {
			panic(fmt.Sprintf(text, v.now, v.old))
		}
	})
	price := moneyText(currency)
	sale := func() bool { return at().old > at().now }
	off := func() int { return percentOff(at().now, at().old) }
	root := ui.Column().BaseStyle(s.Gap(4)).Style(hug).Role(ui.RoleGroup)
	return root.Label(func() string { return price(at().now) }).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(8)).Style(s.Wrap(true)).Children(func() {
			money(func() float64 { return at().now }, currency).Style(size(1.6), bold)
			ui.Show(sale, func() { money(func() float64 { return at().old }, currency).Style(size(0.9), struck) })
			ui.Show(func() bool { return off() > 0 }, func() {
				badge := ui.Row().BaseStyle(row, s.Padding(2, 8)).Style(kept, pill, s.Background(s.Palette.Danger.Alpha(0.12)))
				kit.Arrive(badge, kit.From{Scale: 0.8, Fade: 1}, 120*time.Millisecond).Children(func() {
					ui.Text(func() string { return fmt.Sprintf(o.Save, off()) }).Style(size(0.75), bold, s.TextColor(s.Palette.Danger), kept)
				})
			})
		})
		ui.Show(sale, func() {
			ui.Text(func() string { return fmt.Sprintf(o.Saving, price(max(0, at().old-at().now))) }).Style(size(0.8), s.TextColor(s.Palette.Success))
		})
	})
}
