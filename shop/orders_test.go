package shop

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestOrderStatus(t *testing.T) {
	shows(t, open(t, func() { OrderStatus(always(Shipped), OrderStatusOptions{}) }, 500, 180), "Shipped", "Delivered")
}

func TestOrderCard(t *testing.T) {
	opened := 0
	tt := open(t, func() {
		OrderCard("Order 1042", time.Now(), 95, "USD", always(Shipped), func() { opened++ }, OrderCardOptions{})
	}, 600, 300)
	clicked(t, tt, "View order", sound.Tap)
	if opened != 1 {
		t.Errorf("order opened %d times", opened)
	}
}

func TestOrderCardCopy(t *testing.T) {
	tt := open(t, func() {
		OrderCard("Order 1042", time.Now(), 95, "USD", always(Placed), func() {}, OrderCardOptions{Placed: "Custom placed"})
	}, 600, 300)
	shows(t, tt, "Custom placed")
}

func TestTracking(t *testing.T) {
	events := []TrackEvent{{ID: "s", Label: "Shipped", Location: "Shanghai", Time: time.Now(), Done: true}}
	shows(t, open(t, func() { Tracking(events, TrackingOptions{}) }, 500, 200), "Shanghai", "Shipped")
}

func TestDelivery(t *testing.T) {
	selected := sig("s")
	choices := []DeliveryOption{{"s", "Standard", "Friday", 5}, {"e", "Express", "Tomorrow", 12}}
	tt := open(t, func() { Delivery("Delivery", choices, "USD", selected, DeliveryOptions{}) }, 500, 250)
	clicked(t, tt, "Express", sound.Select)
	holds(t, "selected", selected, "e")
}

func TestFreeShipping(t *testing.T) {
	tt := open(t, func() { FreeShipping(80, 100, "USD", FreeShippingOptions{}) }, 500, 180)
	shows(t, tt, "USD 20.00 away from free shipping")
	tt = open(t, func() { FreeShipping(100, 100, "USD", FreeShippingOptions{}) }, 500, 180)
	shows(t, tt, "Free shipping unlocked")
}

func TestUpsell(t *testing.T) {
	added := lists[string]()
	tt := open(t, func() { Upsell("Related", []Product{testProduct()}, "USD", added, UpsellOptions{}) }, 260, 500)
	clicked(t, tt, "Add Desk lamp", sound.Pop)
	chose(t, "added", added, "lamp")
	uitest.Find(t, tt, "Added Desk lamp")
}

func TestRecently(t *testing.T) {
	shows(t, open(t, func() { Recently("Recent", []Product{testProduct()}, "USD") }, 500, 300), "Desk lamp")
}

// saleIn is a sale ending d after the view starts.
func saleIn(d time.Duration) func() {
	return func() { FlashSale("Flash sale", always(ui.Current().Now().Add(d)), FlashSaleOptions{}) }
}

func TestFlashSale(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(saleIn(90*time.Minute)), 500, 180)
	tt.Advance(2 * time.Second)
	before := strings.Join(tt.Texts(), " ")
	tt.Advance(1500 * time.Millisecond)
	shows(t, tt, "Flash sale")
	if strings.Join(tt.Texts(), " ") == before {
		t.Errorf("countdown did not update: %q", tt.Texts())
	}
}

func TestFlashSaleDeadline(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(saleIn(500*time.Millisecond)), 500, 180)
	tt.Advance(600 * time.Millisecond)
	shows(t, tt, "Sale ended")
}

func TestGiftCard(t *testing.T) {
	shows(t, open(t, func() { GiftCard(50, "USD", "For you", GiftCardOptions{}) }, 400, 240), "USD 50.00", "For you")
}

func TestLoyalty(t *testing.T) {
	tt := open(t, func() { Loyalty(always(200), "Gold", always(50), LoyaltyOptions{}) }, 500, 180)
	shows(t, tt, "200", "50 points to the next tier")
}

func TestLoyaltyOverflow(t *testing.T) {
	tt := open(t, func() { Loyalty(always(math.MaxInt), "Gold", always(1), LoyaltyOptions{}) }, 500, 180)
	uitest.Find(t, tt, fmt.Sprint(math.MaxInt))
	// The widest bar ink run must span nearly the card.
	warn := ui.LightTheme().Warning
	want := color.RGBA{warn.R, warn.G, warn.B, 255}
	img, widest := tt.Image(), 0
	for y := range img.Bounds().Dy() {
		n := 0
		for x := range img.Bounds().Dx() {
			if img.RGBAAt(x, y) == want {
				n++
			}
		}
		widest = max(widest, n)
	}
	if widest < 400 {
		t.Errorf("progress bar spans %d px, want nearly full", widest)
	}
}

func TestBundle(t *testing.T) {
	selected := lists("lamp")
	tt := open(t, func() { Bundle([]Product{testProduct()}, selected, "USD", BundleOptions{}) }, 500, 260)
	clicked(t, tt, "Desk lamp", sound.Toggle)
	chose(t, "selected", selected)
	shows(t, tt, "USD 0.00")
}

func TestMiniCart(t *testing.T) {
	shown := sig(false)
	tt := open(t, func() { MiniCart([]CartItem{{testProduct(), 1}}, "USD", shown, MiniCartOptions{}) }, 500, 300)
	clicked(t, tt, "Cart", sound.Open)
	holds(t, "open", shown, true)
	shows(t, tt, "Desk lamp")
}

func TestMiniCartPopover(t *testing.T) {
	shown := sig(false)
	tt := open(t, func() {
		MiniCart([]CartItem(nil), "USD", shown, MiniCartOptions{})
		ui.Text("after")
	}, 500, 300)
	before := uitest.Find(t, tt, "after")
	uitest.Click(t, tt, "Cart")
	tt.Frame()
	if after := uitest.Find(t, tt, "after"); after.Y != before.Y {
		t.Errorf("popover moved content: before %v after %v", before.Y, after.Y)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	holds(t, "open after Escape", shown, false)
}

func TestReceiptSoldOut(t *testing.T) {
	product := testProduct()
	product.Stock = 0
	tt := open(t, func() { Receipt("R-42", []CartItem{{product, 1}}, "USD", ReceiptOptions{}) }, 500, 300)
	shows(t, tt, "USD 80.00")
}

func TestReceipt(t *testing.T) {
	tt := open(t, func() { Receipt("R-42", []CartItem{{testProduct(), 2}}, "USD", ReceiptOptions{}) }, 500, 300)
	shows(t, tt, "R-42", "USD 160.00")
}
