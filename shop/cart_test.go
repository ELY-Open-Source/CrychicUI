package shop

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCartDrawer(t *testing.T) {
	opened := 0
	items := []CartItem{{Product: testProduct(), Quantity: 2}}
	tt := open(t, func() { CartDrawer(items, "USD", func() { opened++ }, CartDrawerOptions{}) }, 500, 300)
	shows(t, tt, "USD 160.00")
	clicked(t, tt, "Checkout", sound.Open)
	if opened != 1 {
		t.Errorf("checkout opened %d times", opened)
	}
}

func TestCartRow(t *testing.T) {
	item, removed := sig(CartItem{Product: testProduct(), Quantity: 1}), 0
	tt := open(t, func() { CartRow(item, "USD", func() { removed++ }, CartRowOptions{}) }, 600, 220)
	clicked(t, tt, "Increase", sound.Tick)
	if got := item.Peek().Quantity; got != 2 {
		t.Errorf("quantity %d", got)
	}
	clicked(t, tt, "Remove", sound.Delete)
	if removed != 1 {
		t.Errorf("row removed %d times", removed)
	}
}

func TestCartRowCollapse(t *testing.T) {
	item, here := sig(CartItem{Product: testProduct(), Quantity: 1}), sig(true)
	tt := open(t, func() {
		ui.Show(here, func() { CartRow(item, "USD", func() { here.Set(false) }, CartRowOptions{}) })
		ui.Text("after")
	}, 600, 250)
	before := uitest.Find(t, tt, "after")
	uitest.Click(t, tt, "Remove")
	tt.Advance(50 * time.Millisecond)
	during := uitest.Find(t, tt, "after")
	uitest.Settles(t, tt, "removed row")
	if after := uitest.Find(t, tt, "after"); !(after.Y < during.Y && during.Y < before.Y) {
		t.Errorf("following text at %v, %v, %v; want a gradual rise", before.Y, during.Y, after.Y)
	}
}

func TestCartRowTwice(t *testing.T) {
	first, second := sig(CartItem{Product: testProduct(), Quantity: 1}), sig(CartItem{Product: testProduct(), Quantity: 2})
	tt := open(t, func() {
		CartRow(first, "USD", func() {}, CartRowOptions{})
		CartRow(second, "USD", func() {}, CartRowOptions{})
	}, 600, 350)
	shows(t, tt, "Desk lamp", "USD 160.00")
}

func TestCheckoutSteps(t *testing.T) {
	current := sig(Cart)
	tt := open(t, func() { CheckoutSteps(current, CheckoutStepsOptions{}) }, 500, 180)
	clicked(t, tt, "Payment", sound.Tick)
	holds(t, "step", current, Payment)
}

func TestOrderSummary(t *testing.T) {
	lines := []SummaryLine{{"s", "Subtotal", 100}, {"d", "Discount", -10}, {"t", "Tax", 5}}
	tt := open(t, func() { OrderSummary(lines, "USD", OrderSummaryOptions{}) }, 500, 250)
	shows(t, tt, "USD 95.00", "USD -10.00")
}

func TestCoupon(t *testing.T) {
	code, applied := sig("SAVE"), sig("")
	tt := open(t, func() { Coupon(code, []string{"SAVE"}, applied, CouponOptions{}) }, 500, 220)
	clicked(t, tt, "Apply", sound.Success)
	holds(t, "applied", applied, "SAVE")
	code.Set("BAD")
	tt.Frame()
	clicked(t, tt, "Apply", sound.Error)
	shows(t, tt, "Invalid coupon")
}

func TestCouponEdit(t *testing.T) {
	code, applied, changed := sig(""), sig(""), 0
	tt := open(t, func() {
		Coupon(code, []string{"SAVE"}, applied, CouponOptions{}).OnChange(func() { changed++ })
	}, 500, 220)
	uitest.Click(t, tt, "Coupon code")
	tt.Type("S")
	tt.Frame()
	if changed != 1 {
		t.Errorf("edits reported %d changes", changed)
	}
}

func TestVariants(t *testing.T) {
	colors := []VariantStock{{ID: "r", Name: "Red", Stock: 2}, {ID: "b", Name: "Blue"}}
	sizes := []VariantStock{{ID: "m", Name: "M", Stock: 3}}
	color, size := sig(""), sig("")
	tt := open(t, func() { Variants(colors, sizes, color, size, VariantsOptions{}) }, 500, 250)
	clicked(t, tt, "Red (2 left)", sound.Select)
	clicked(t, tt, "M (3 left)", sound.Select)
	holds(t, "color", color, "r")
	holds(t, "size", size, "m")
}

func TestStock(t *testing.T) {
	for count, want := range map[int]string{0: "Out of stock", 2: "Low stock", 8: "In stock"} {
		shows(t, open(t, func() { Stock(always(count), StockOptions{}) }, 250, 120), want)
	}
}
