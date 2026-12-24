package shop

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductCardOptions word the card.
type ProductCardOptions struct {
	Add, Added, SoldOut string
	// Sale words the badge, "%d" taking the percent off.
	Sale string
}

// ProductCard shows image, price, rating and add; cue Pop.
func ProductCard(p func() Product, currency string, added *ui.Signal[bool], o ProductCardOptions) ui.Element {
	now := product("ProductCard", p, func(p Product) {
		if p.Image == nil || added == nil {
			panic(fmt.Sprintf("shop: ProductCard %q needs an image and bound state", p.Name))
		}
	})
	ui.Untrack(now) // a nil added panics before its use
	def(&o.Add, "Add to cart")
	def(&o.Added, "Added")
	def(&o.SoldOut, "Sold out")
	def(&o.Sale, "-%d%%")
	name := func() string { return now().Name }
	root := kit.Lift(kit.Card().Style(filled, clipped).Role(ui.RoleGroup).Label(name).Group())
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Box().Style(single, filled, clipped).Children(func() {
			picture(func() *ui.Bitmap { return now().Image }).Style(cell, framed(4.0/3), zooms)
			ui.DynamicOn(func() int { return percentOff(now().Price, now().OldPrice) }, func(off int) {
				if off > 0 {
					ui.Box().BaseStyle(s.Margin(8)).Style(cell, hug, s.JustifySelf(s.Start)).Children(func() {
						SaleBadge(off, SaleBadgeOptions{Format: o.Sale})
					})
				}
			})
		})
		ui.Column().BaseStyle(s.Gap(6), s.Padding(12)).Style(filled).Children(func() {
			brand := func() string { return now().Brand }
			when(brand, func() { kit.Muted(brand).Style(size(0.7), bold) })
			ui.Text(name).Style(bold, size(0.9), line)
			ui.Show(func() bool { return now().Reviews > 0 }, func() {
				ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
					stars(func() float64 { return now().Rating }, 3)
					kit.Muted(func() string { return "(" + strconv.Itoa(now().Reviews) + ")" }).Style(size(0.7))
				})
			})
			ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(6)).Children(func() {
				money(func() float64 { return now().Price }, currency).Style(bold)
				ui.Show(func() bool { return now().OldPrice > now().Price }, func() {
					money(func() float64 { return now().OldPrice }, currency).Style(size(0.75), struck)
				})
			})
			productAdd(root, now, added, o)
		})
	})
}

// productAdd is the card's button: add, added or sold out.
func productAdd(root ui.Element, now func() Product, added *ui.Signal[bool], o ProductCardOptions) {
	say := func(out, in, add string) func() string {
		return func() string {
			switch {
			case now().Stock == 0:
				return out
			case added.Get():
				return in
			}
			return add
		}
	}
	name := say(o.SoldOut, o.Added, o.Add)
	b := kit.Press(ui.ButtonBase().BaseStyle(middle, s.Padding(6, 12)).Label(name).Disabled(func() bool { return now().Stock == 0 }).
		Style(filled, round(), solid, s.When(added, done)))
	b.OnClick(func() {
		if added.Peek() {
			return
		}
		added.Set(true)
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ProductCard", "added")
	}).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(6)).Children(func() {
			swap(say("ban", "check", "shopping-bag"), 14)
			ui.Text(name).ContentTransition(ui.ContentTransition{}).Style(bold, kept)
		})
	})
}

// percentOff is the whole percent saved, rounded down.
func percentOff(price, old float64) int {
	if old <= price {
		return 0
	}
	return min(100, int(math.Floor((old-price)/old*100+1e-9)))
}
