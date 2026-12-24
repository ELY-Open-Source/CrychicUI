package shop

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FreeShippingOptions word the bar; Remaining takes the amount left.
type FreeShippingOptions struct{ Remaining, Free string }

// FreeShipping fills a bar toward free shipping, green when reached.
func FreeShipping[A, T ui.FloatValue](amount A, threshold T, currency string, o FreeShippingOptions) ui.Element {
	const text = "shop: FreeShipping needs amounts and a positive threshold, got %v of %v"
	have, need := num(amount), num(threshold)
	if have == nil || need == nil || currency == "" {
		panic(fmt.Sprintf(text, any(amount), any(threshold)))
	}
	def(&o.Remaining, "%s away from free shipping")
	def(&o.Free, "Free shipping unlocked")
	type goal struct{ have, need float64 }
	now := valid(func() goal { return goal{have(), need()} }, func(g goal) {
		if g.have < 0 || g.need <= 0 || !finite(g.have) || !finite(g.need) || currency == "" {
			panic(fmt.Sprintf(text, g.have, g.need))
		}
	})
	reached := func() bool { return now().have >= now().need }
	ink := pick(reached, s.Palette.Success, s.Palette.Accent)
	root := ui.Row().BaseStyle(row, s.Gap(12), s.Padding(12)).Style(filled, round(), edge).Role(ui.RoleGroup)
	price := moneyText(currency)
	return kit.Arrive(root, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
		tile(10, round(), eased, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
			swap(pick(reached, "package-check", "truck"), 18)
		})
		ui.Column().BaseStyle(s.Gap(8)).Style(rest).Children(func() {
			ui.Text(func() string {
				if reached() {
					return o.Free
				}
				return fmt.Sprintf(o.Remaining, price(now().need-now().have))
			}).ContentTransition(ui.ContentTransition{}).Style(size(0.85), filled, eased, s.When(reached, bold, s.TextColor(s.Palette.Success)))
			ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
				at := ui.AnimateTo(func() float32 { return float32(min(1, now().have/now().need)) }, ui.Smooth)
				green := ui.AnimateTo(func() float32 { return unit(reached()) }, ui.Snappy)
				bar := ui.Box().BaseStyle(s.Height(6)).Style(s.Grow(1), pill, s.Background(s.Palette.Surface))
				fills(bar, at, true, func(t *ui.Theme) s.Color {
					return t.Resolve(t.Accent).Mix(t.Resolve(t.Success), green.Peek())
				})
				repaint(bar, green.Get)
				kit.Muted(func() string { return price(now().need) }).Style(size(0.7), kept)
			})
		})
	})
}
