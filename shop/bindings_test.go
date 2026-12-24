package shop

import (
	"bytes"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// TestBindings edits by hand, then sets from outside.
func TestBindings(t *testing.T) {
	lamp, mug := testProduct(), named("Mug", 24)
	item := func(n int) CartItem { return CartItem{lamp, n} }
	colors := []VariantStock{{ID: "r", Name: "Red", Stock: 2}, {ID: "b", Name: "Blue", Stock: 9}}
	pictures := []ProductImage{{"a", dark()}, {"b", bitmap()}}
	cats := []Category{{ID: "l", Name: "Lighting", Image: bitmap()}, {ID: "d", Name: "Desks", Image: bitmap()}}
	speeds := []DeliveryOption{{"s", "Standard", "Fri", 0}, {"e", "Express", "Tue", 12}}
	review := testReviews()[0]
	type part struct {
		view func() ui.Element
		set  func()
	}
	for _, tc := range []struct {
		name string
		// edits are clicks that together report changes.
		edits   []string
		changes int
		make    func() part
	}{
		{"ProductCard", []string{"Add to cart"}, 1, func() part {
			v := sig(false)
			return part{func() ui.Element { return ProductCard(always(lamp), "USD", v, ProductCardOptions{}) }, func() { v.Set(true) }}
		}},
		{"ProductGallery", []string{"Image 2", "Previous image"}, 2, func() part {
			v := sig("a")
			return part{func() ui.Element { return ProductGallery(pictures, v, ProductGalleryOptions{}) }, func() { v.Set("b") }}
		}},
		{"ProductPrice", nil, 0, func() part {
			v := sig(80.0)
			return part{func() ui.Element { return ProductPrice(v, 100, "USD", ProductPriceOptions{}) }, func() { v.Set(60) }}
		}},
		{"CartIcon", nil, 0, func() part {
			v := sig(3)
			return part{func() ui.Element { return CartIcon(v.Get, CartIconOptions{}) }, func() { v.Set(0) }}
		}},
		{"CartDrawer", nil, 0, func() part {
			v := lists(item(1))
			return part{func() ui.Element { return CartDrawer(v, "USD", func() {}, CartDrawerOptions{}) }, func() { v.Set(nil) }}
		}},
		{"CartRow", []string{"Increase", "Decrease"}, 2, func() part {
			v := sig(item(1))
			return part{func() ui.Element { return CartRow(v, "USD", func() {}, CartRowOptions{}) }, func() { v.Set(item(3)) }}
		}},
		{"CheckoutSteps", []string{"Payment", "Payment"}, 1, func() part {
			v := sig(Cart)
			return part{func() ui.Element { return CheckoutSteps(v, CheckoutStepsOptions{}) }, func() { v.Set(Done) }}
		}},
		{"OrderSummary", nil, 0, func() part {
			v := lists(SummaryLine{"s", "Subtotal", 100})
			return part{func() ui.Element { return OrderSummary(v, "USD", OrderSummaryOptions{}) },
				func() { v.Set([]SummaryLine{{"s", "Subtotal", 100}, {"d", "Discount", -10}}) }}
		}},
		{"Coupon", []string{"Apply", "Apply"}, 1, func() part {
			code, v := sig("SAVE"), sig("")
			return part{func() ui.Element { return Coupon(code, []string{"SAVE"}, v, CouponOptions{}) }, func() { v.Set("SAVE") }}
		}},
		{"Variants", []string{"Red (2 left)", "Red (2 left)"}, 1, func() part {
			color, size := sig(""), sig("")
			return part{func() ui.Element { return Variants(colors, colors[1:], color, size, VariantsOptions{Stock: "%d left"}) },
				func() { color.Set("r") }}
		}},
		{"Stock", nil, 0, func() part {
			v := sig(9)
			return part{func() ui.Element { return Stock(v.Get, StockOptions{}) }, func() { v.Set(0) }}
		}},
		{"Reviews", nil, 0, func() part {
			v := lists(testReviews()...)
			return part{func() ui.Element { return Reviews(v, ReviewsOptions{}) }, func() { v.Set(testReviews()[:1]) }}
		}},
		{"ReviewCard", []string{"Helpful (2)"}, 1, func() part {
			v := sig(false)
			return part{func() ui.Element { return ReviewCard(always(review), v, ReviewCardOptions{}) }, func() { v.Set(true) }}
		}},
		{"Wishlist", []string{"Save", "Saved"}, 2, func() part {
			v := sig(false)
			return part{func() ui.Element { return Wishlist(always(lamp), "USD", v, WishlistOptions{}) }, func() { v.Set(true) }}
		}},
		{"Compare", nil, 0, func() part {
			v := lists(lamp, mug)
			return part{func() ui.Element {
				return Compare(v, []CompareSpec{{"m", "Material", []string{"Wood", "Clay"}}}, "USD")
			}, func() { turn(v) }}
		}},
		{"Categories", []string{"Desks", "Desks"}, 1, func() part {
			v := sig("")
			return part{func() ui.Element { return Categories(cats, v, CategoriesOptions{}) }, func() { v.Set("l") }}
		}},
		{"ShopFilters", []string{"B", "4 stars", "4 stars"}, 3, func() part {
			v := lists[string]()
			return part{func() ui.Element {
				return ShopFilters(sig(0.0), sig(1000.0), []string{"A", "B"}, v, sig(0), ShopFiltersOptions{})
			}, func() { v.Set([]string{"A"}) }}
		}},
		{"SortBar", []string{"Sort by", "Newest"}, 1, func() part {
			v := sig("Featured")
			return part{func() ui.Element { return SortBar(always(9), v, []string{"Featured", "Newest"}, SortBarOptions{}) }, func() { v.Set("Newest") }}
		}},
		{"OrderStatus", nil, 0, func() part {
			v := sig(Placed)
			return part{func() ui.Element { return OrderStatus(v.Get, OrderStatusOptions{}) }, func() { v.Set(Delivered) }}
		}},
		{"OrderCard", nil, 0, func() part {
			v := sig(Placed)
			return part{func() ui.Element {
				return OrderCard("Order 1", time.Unix(0, 0), 10, "USD", v.Get, func() {}, OrderCardOptions{})
			}, func() { v.Set(Shipped) }}
		}},
		{"Tracking", nil, 0, func() part {
			v := lists(TrackEvent{ID: "s", Label: "Shipped", Location: "Reno"})
			return part{func() ui.Element { return Tracking(v, TrackingOptions{}) },
				func() { v.Set([]TrackEvent{{ID: "s", Label: "Shipped", Location: "Reno", Done: true}}) }}
		}},
		{"Delivery", []string{"Express", "Express"}, 1, func() part {
			v := sig("s")
			return part{func() ui.Element { return Delivery("Speed", speeds, "USD", v, DeliveryOptions{}) }, func() { v.Set("e") }}
		}},
		{"FreeShipping", nil, 0, func() part {
			v := sig(20.0)
			return part{func() ui.Element { return FreeShipping(v, 100, "USD", FreeShippingOptions{}) }, func() { v.Set(120) }}
		}},
		{"Upsell", []string{"Add Mug", "Added Mug"}, 1, func() part {
			v := lists[string]()
			return part{func() ui.Element { return Upsell("More", []Product{lamp, mug}, "USD", v, UpsellOptions{}) }, func() { v.Set([]string{"Mug"}) }}
		}},
		{"Recently", nil, 0, func() part {
			v := lists(lamp)
			return part{func() ui.Element { return Recently("Recent", v, "USD") }, func() { v.Set([]Product{lamp, mug}) }}
		}},
		{"FlashSale", nil, 0, func() part {
			v := sig(time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC))
			return part{func() ui.Element { return FlashSale("Sale", v.Get, FlashSaleOptions{}) }, func() { v.Set(time.Unix(1, 0)) }}
		}},
		{"GiftCard", nil, 0, func() part {
			v := sig("For you")
			return part{func() ui.Element { return GiftCard(50, "USD", v, GiftCardOptions{}) }, func() { v.Set("Enjoy") }}
		}},
		{"Loyalty", nil, 0, func() part {
			v := sig(50)
			return part{func() ui.Element { return Loyalty(always(200), "Gold", v.Get, LoyaltyOptions{}) }, func() { v.Set(0) }}
		}},
		{"Bundle", []string{"Mug", "Mug"}, 2, func() part {
			v := lists("lamp")
			return part{func() ui.Element { return Bundle([]Product{lamp, mug}, v, "USD", BundleOptions{Off: 0.1}) }, func() { v.Set([]string{"lamp", "Mug"}) }}
		}},
		{"Receipt", nil, 0, func() part {
			v := lists(item(1))
			return part{func() ui.Element { return Receipt("R-42", v, "USD", ReceiptOptions{}) }, func() { v.Set([]CartItem{item(2)}) }}
		}},
		{"Returns", []string{"Mug", "Late", "Late"}, 2, func() part {
			v := sig("")
			return part{func() ui.Element {
				return Returns([]Product{lamp, mug}, "USD", []string{"Late"}, sig(""), v, ReturnsOptions{})
			},
				func() { v.Set("Late") }}
		}},
		{"Seller", []string{"Follow", "Following"}, 2, func() part {
			v := sig(false)
			return part{func() ui.Element { return Seller("Lumen", 4.8, v, SellerOptions{}) }, func() { v.Set(true) }}
		}},
		{"QandA", []string{"Ask"}, 1, func() part {
			v := lists[Question]()
			return part{func() ui.Element { return QandA(v, sig("Why?"), QandAOptions{}) }, func() { v.Set([]Question{{"1", "Why?", "So."}}) }}
		}},
		{"SizeGuide", []string{"Size guide"}, 1, func() part {
			v := sig(false)
			return part{func() ui.Element { return SizeGuide([]SizeRow{{"m", "M", "96", "80"}}, v, SizeGuideOptions{}) }, func() { v.Set(true) }}
		}},
		{"Specs", nil, 0, func() part {
			v := lists(testGroups()...)
			return part{func() ui.Element { return Specs(v) },
				func() { v.Set([]SpecGroup{{ID: "d", Name: "Size", Rows: []SpecRow{{"h", "Height", "50 cm"}}}}) }}
		}},
		{"StoreHours", nil, 0, func() part {
			v := sig(time.Date(2026, 10, 23, 12, 0, 0, 0, time.UTC))
			return part{func() ui.Element { return StoreHours(v.Get, fridayHours("09:00", "17:00"), StoreHoursOptions{}) },
				func() { v.Set(v.Peek().Add(12 * time.Hour)) }}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := 0
			show := func(p part) *ui.Tester {
				changed = 0
				tt := uitest.Open(t, uitest.Padded(func() { p.view().OnChange(func() { changed++ }) }), 520, 640)
				tt.Advance(2 * time.Second)
				return tt
			}
			tt := show(tc.make())
			for _, name := range tc.edits {
				uitest.Click(t, tt, name)
				tt.Advance(time.Second)
			}
			if changed != tc.changes {
				t.Errorf("clicks %q reported %d changes, want %d", tc.edits, changed, tc.changes)
			}
			p := tc.make()
			tt = show(p)
			before := bytes.Clone(tt.Image().Pix)
			p.set()
			tt.Advance(2 * time.Second)
			if bytes.Equal(before, tt.Image().Pix) {
				t.Error("a value set outside changed no pixel")
			}
			if changed != 0 {
				t.Errorf("a value set outside reported %d changes", changed)
			}
		})
	}
}
