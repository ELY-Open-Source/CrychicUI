package shop

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ShopFiltersOptions are the filter copy and price range.
type ShopFiltersOptions struct {
	Title, Price, Brands, Rating string
	// Stars names a rating row; Up follows its stars.
	Stars, Up      string
	Currency       string
	Min, Max, Step float64
}

var (
	brandsBase = s.Of(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(4))
	filterRow  = s.Of(row, s.Gap(8), s.Padding(4, 6))
)

// ShopFilters edits price, brands and a minimum rating; cue Toggle.
func ShopFilters[V ui.ListValue[string]](low, high *ui.Signal[float64], brands V, chosen *ui.Signal[[]string], rating *ui.Signal[int], o ShopFiltersOptions) ui.Element {
	refuse := func(n int) {
		panic(fmt.Sprintf("shop: ShopFilters needs bound filters, one flag per brand and a rating in 0..4, got %d brands", n))
	}
	read := kit.List[string](brands)
	if low == nil || high == nil || read == nil || chosen == nil || rating == nil {
		refuse(0)
	}
	def(&o.Title, "Filters")
	def(&o.Price, "Price")
	def(&o.Brands, "Brands")
	def(&o.Rating, "Rating")
	def(&o.Stars, "%d stars")
	def(&o.Up, "& up")
	def(&o.Currency, "USD")
	if o.Min == 0 && o.Max == 0 {
		o.Min, o.Max, o.Step = 0, 1000, 10
	}
	list := listed(read, func(b string) string { return b }, fmt.Sprintf("shop: ShopFilters %q", o.Title), func(all []string) {
		for i, b := range all {
			if b == "" || slices.Index(all, b) != i {
				panic(fmt.Sprintf("shop: ShopFilters brand %q must be unique text", b))
			}
		}
		if len(all) == 0 || !subset(chosen.Get(), all) || rating.Get() < 0 || rating.Get() > 4 {
			refuse(len(all))
		}
	})
	active := func() int {
		return len(chosen.Get()) + int(unit(rating.Get() > 0)) + int(unit(low.Get() > o.Min || high.Get() < o.Max))
	}
	root := card(8).Role(ui.RoleGroup)
	section := func(title string, last bool, body func()) {
		ui.Column().BaseStyle(s.Gap(8), s.Padding(12)).Style(filled, below, lastEdge(always(last))).Children(func() {
			ui.Text(title).Style(bold, size(0.85), kept)
			body()
		})
	}
	return root.Children(func() {
		kit.CardHead("sliders-horizontal", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(active()) }, s.Palette.Accent).
				Style(s.Opacity(func() float32 { return unit(active() > 0) }))
		})
		section(o.Price, false, func() {
			choice.RangeSlider(o.Price, low, high, o.Min, o.Max, o.Step, choice.RangeSliderOptions{}).OnChange(func() { root.SetChanged() })
			price := moneyText(o.Currency)
			kit.Numeric(func() string { return price(low.Get()) + " – " + price(high.Get()) }).Style(size(0.8), muted)
		})
		section(o.Brands, false, func() {
			ui.Box().BaseStyle(brandsBase).Style(filled).Children(func() {
				list.each(func(brand string, _ func() string) {
					on := func() bool { return slices.Contains(chosen.Get(), brand) }
					b := kit.Press(ui.ButtonBase().BaseStyle(filterRow).Label(brand).Checked(on).Style(s.MinWidth(0), round(), plain))
					kit.OnClick(b, sound.Toggle, func() {
						chosen.Set(flip(chosen.Peek(), brand))
						root.SetChanged()
						kit.Log("ShopFilters", "brand", "index", list.at(brand), "chosen", slices.Contains(chosen.Peek(), brand))
					}).Children(func() {
						checkbox(on)
						ui.Text(brand).Style(size(0.85), rest, s.SingleLine(true))
					})
				})
			})
		})
		section(o.Rating, true, func() {
			for n := 4; n >= 1; n-- {
				ratingRow(n, rating, o, func() { root.SetChanged() })
			}
		})
	})
}

// ratingRow picks a minimum rating, or none again.
func ratingRow(n int, rating *ui.Signal[int], o ShopFiltersOptions, changed func()) {
	on := func() bool { return rating.Get() == n }
	b := kit.Press(ui.ButtonBase().BaseStyle(filterRow).Label(fmt.Sprintf(o.Stars, n)).Checked(on).
		Style(filled, round(), plain, s.Checked(s.Background(s.Palette.Accent.Alpha(0.1)))))
	kit.OnClick(b, sound.Toggle, func() {
		if rating.Peek() == n {
			rating.Set(0)
		} else {
			rating.Set(n)
		}
		changed()
		kit.Log("ShopFilters", "rating", "value", rating.Peek())
	}).Children(func() {
		radio(on)
		starRow(always(float32(n)), 3.5)
		kit.Muted(o.Up).Style(size(0.8), kept)
	})
}
