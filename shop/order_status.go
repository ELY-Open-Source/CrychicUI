package shop

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderStage is one order tracking stage.
type OrderStage uint8

// Order stages.
const (
	Placed OrderStage = iota
	Packed
	Shipped
	Delivered
)

// OrderStatusOptions name the stages; Dates sit under them.
type OrderStatusOptions struct {
	Placed, Packed, Shipped, Delivered string
	// Dates follow; nil shows none.
	Dates func() [4]string
}

var stageGlyphs = [...]string{"receipt", "package", "truck", "house"}

func stageNames(o *OrderStatusOptions) [4]string {
	def(&o.Placed, "Placed")
	def(&o.Packed, "Packed")
	def(&o.Shipped, "Shipped")
	def(&o.Delivered, "Delivered")
	return [4]string{o.Placed, o.Packed, o.Shipped, o.Delivered}
}

func stageInk(v OrderStage) s.Color {
	return [...]s.Color{s.Palette.TextMuted, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}[v]
}

// OrderStatus tracks an order through icon steps and filling lines.
func OrderStatus(current func() OrderStage, o OrderStatusOptions) ui.Element {
	if current == nil {
		panic("shop: OrderStatus requires non-nil current")
	}
	now := valid(current, func(v OrderStage) {
		if v > Delivered {
			panic(fmt.Sprintf("shop: OrderStatus needs a stage up to Delivered, got %d", v))
		}
	})
	names := stageNames(&o)
	return ui.Row().Style(filled, s.Align(s.Start)).Role(ui.RoleGroup).Children(func() {
		for i, name := range names {
			step := OrderStage(i)
			passed, on := func() bool { return step < now() }, func() bool { return step == now() }
			if i > 0 {
				link(17, s.Palette.Success, func() bool { return step <= now() })
			}
			one := ui.Column().BaseStyle(s.Gap(6), s.Align(s.Center)).Style(kept)
			kit.Arrive(one, kit.From{Y: 4, Fade: 1}, time.Duration(i)*60*time.Millisecond).Children(func() {
				stepDot(9, 1, 0.2, ui.Bouncy, func() bool { return step <= now() }, on).
					Style(s.When(passed, s.Background(s.Palette.Success))).
					Children(func() { swap(pick(passed, "check", stageGlyphs[i]), 16) })
				ui.Text(name).Style(size(0.75), kept, s.When(on, bold), s.When(func() bool { return step > now() }, muted))
				if o.Dates != nil {
					date := func() string { return o.Dates()[i] }
					when(date, func() { kit.Muted(date).Style(size(0.7), kept) })
				}
			})
		}
	})
}
