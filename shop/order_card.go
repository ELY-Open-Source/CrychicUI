package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderCardOptions word the card; Images show up to four items.
type OrderCardOptions struct {
	Open                               string
	Placed, Packed, Shipped, Delivered string
	// Date lays out the order date; More counts hidden images.
	Date, More string
	Images     []*ui.Bitmap
}

var orderBase = s.Of(s.Gap(12), s.Align(s.Stretch), s.Padding(12))

// OrderCard shows number, date, total and status; cue Tap.
func OrderCard(number string, when time.Time, total float64, currency string, status func() OrderStage, onOpen func(), o OrderCardOptions) ui.Element {
	text := fmt.Sprintf("shop: OrderCard %q needs a total, currency, known status and bound state", number)
	if number == "" || total < 0 || !finite(total) || currency == "" || status == nil || onOpen == nil {
		panic(text)
	}
	for _, img := range o.Images {
		if img == nil {
			panic(fmt.Sprintf("shop: OrderCard %q images must not be nil", number))
		}
	}
	def(&o.Open, "View order")
	def(&o.Date, "Jan 2, 2006")
	def(&o.More, "+%d")
	names := stageNames(&OrderStatusOptions{Placed: o.Placed, Packed: o.Packed, Shipped: o.Shipped, Delivered: o.Delivered})
	now := valid(status, func(v OrderStage) {
		if v > Delivered {
			panic(text)
		}
	})
	ink := func() s.Color { return stageInk(now()) }
	root := kit.Lift(kit.Press(ui.ButtonBase().BaseStyle(orderBase).Label(o.Open).Group().Style(filled, round(), edge,
		s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.06)}),
		mixed(func(mix func(a, b s.Color, k float32) s.Color) s.Attr {
			return s.Hover(s.Background(mix(s.Palette.Background, s.Palette.SurfaceHover, 0.6)), s.BorderColor(mix(s.Palette.Border, s.Palette.Accent, 0.5)))
		}))))
	kit.OnClick(root, sound.Tap, func() {
		kit.Log("OrderCard", "opened")
		onOpen()
	})
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
		ui.Row().BaseStyle(row, s.Gap(10)).Style(filled).Children(func() {
			tile(10, round(), s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) })).Children(func() {
				ui.DynamicOn(now, func(v OrderStage) { glyph(stageGlyphs[v], 18) })
			})
			ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
				ui.Text(number).Style(bold, line)
				kit.Muted(when.Format(o.Date)).Style(size(0.75))
			})
			ui.Column().BaseStyle(s.Gap(4), s.Align(s.End)).Style(kept).Children(func() {
				money(always(total), currency).Style(bold)
				kit.Chip(func() string { return names[now()] }, ink)
			})
		})
		ui.Row().BaseStyle(row, s.Gap(8)).Style(filled).Children(func() {
			ui.Row().BaseStyle(row, s.Gap(6)).Style(rest).Children(func() {
				for _, img := range o.Images[:min(4, len(o.Images))] {
					thumb(always(img), 10)
				}
				if n := len(o.Images) - 4; n > 0 {
					tile(10, round(), s.Background(s.Palette.Surface)).Children(func() {
						kit.Numeric(fmt.Sprintf(o.More, n)).Style(size(0.75), bold, muted)
					})
				}
				if len(o.Images) == 0 {
					track(now)
				}
			})
			glyph("chevron-right", 16).Style(muted, nudged)
		})
		if len(o.Images) > 0 {
			track(now)
		}
	})
}

// track is four segments, filled through the order's stage.
func track(now func() OrderStage) {
	ui.Row().BaseStyle(row, s.Gap(4)).Style(filled).Children(func() {
		for i := range 4 {
			ui.Box().BaseStyle(s.Height(4)).Style(s.Grow(1), s.Basis(0), pill, smooth, s.Background(func() s.Color {
				if OrderStage(i) <= now() {
					return stageInk(now())
				}
				return s.Palette.Border
			}))
		}
	})
}
