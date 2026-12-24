package shop

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StockOptions word stock states; Low may take the count.
type StockOptions struct{ In, Low, Out string }

var stockBase = s.Of(row, s.Gap(6), s.Padding(3, 10))

// Stock is a colored pill: in stock, low or out.
func Stock(count func() int, o StockOptions) ui.Element {
	if count == nil {
		panic("shop: Stock requires non-nil count")
	}
	def(&o.In, "In stock")
	def(&o.Low, "Low stock")
	def(&o.Out, "Out of stock")
	n := valid(count, func(v int) {
		if v < 0 {
			panic(fmt.Sprintf("shop: Stock count %d must not be negative", v))
		}
	})
	text := func() string {
		switch v := n(); {
		case v == 0:
			return o.Out
		case v >= 5:
			return o.In
		case strings.Contains(o.Low, "%d"):
			return fmt.Sprintf(o.Low, v)
		}
		return o.Low
	}
	ink := func() s.Color {
		switch v := n(); {
		case v == 0:
			return s.Palette.Danger
		case v < 5:
			return s.Palette.Warning
		}
		return s.Palette.Success
	}
	root := ui.Row().BaseStyle(stockBase).Role(ui.RoleStatus).Label(text).
		Style(hug, pill, eased, s.TextColor(ink), s.Background(func() s.Color { return ink().Alpha(0.12) }))
	return kit.Arrive(root, kit.From{Scale: 0.9, Fade: 1}, 0).Children(func() {
		ui.Box().BaseStyle(s.Size(8, 8)).Style(pill, s.Background(ink))
		ui.Text(text).ContentTransition(ui.ContentTransition{}).Style(size(0.8), bold, kept)
	})
}
