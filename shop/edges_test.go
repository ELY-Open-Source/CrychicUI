package shop

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSpacingScalesTheParts(t *testing.T) {
	var c *ui.Context
	tt := open(t, func() {
		c = ui.Current()
		CartRow(sig(CartItem{testProduct(), 1}), "USD", func() {}, CartRowOptions{})
		Wishlist(always(testProduct()), "USD", sig(false), WishlistOptions{})
		ProductGallery([]ProductImage{{"a", bitmap()}, {"b", bitmap()}}, sig("a"), ProductGalleryOptions{})
	}, 700, 1200)
	want := map[string]float32{"Increase": 28, "Remove": 32, "Save": 40, "Next image": 36, "Image 2": 56}
	check := func(spacing string, k float32) {
		t.Helper()
		for name, side := range want {
			if r := uitest.Find(t, tt, name); r.W != side*k || r.H != side*k {
				t.Errorf("%s at spacing %s: %v by %v, want %v", name, spacing, r.W, r.H, side*k)
			}
		}
	}
	check("4", 1)
	th := *c.Theme()
	th.Spacing = 6
	c.SetTheme(&th)
	tt.Advance(time.Second)
	check("6", 1.5)
}

func TestRefusals(t *testing.T) {
	lamp, none := testProduct(), func() {}
	twin := named("Desk lamp", 10)
	refuses(t, `shop: AddToCart "" needs a label and state`, func() { AddToCart("", none, AddToCartOptions{}) })
	refuses(t, `shop: CartIcon count -1 must not be negative`, func() { CartIcon(always(-1), CartIconOptions{}) })
	refuses(t, `shop: Stock count -1 must not be negative`, func() { Stock(always(-1), StockOptions{}) })
	refuses(t, `shop: SaleBadge percent 0 is outside 1..100`, func() { SaleBadge(0, SaleBadgeOptions{}) })
	refuses(t, `shop: ThankYou needs an order number`, func() { ThankYou("", ThankYouOptions{}) })
	refuses(t, `shop: CartRow needs an item and state`, func() { CartRow(nil, "USD", none, CartRowOptions{}) })
	refuses(t, `shop: CartDrawer needs a currency and checkout state`, func() { CartDrawer([]CartItem{}, "", none, CartDrawerOptions{}) })
	refuses(t, `shop: ProductCard "Desk lamp" needs an image and bound state`,
		func() { ProductCard(always(lamp), "USD", nil, ProductCardOptions{}) })
	refuses(t, `shop: ProductPrice needs old 0 or at least current, got 80 and 70`,
		func() { ProductPrice(80, 70, "USD", ProductPriceOptions{}) })
	refuses(t, `shop: Compare needs two or three products and a currency, got 1`,
		func() { Compare([]Product{lamp}, []CompareSpec{}, "USD") })
	refuses(t, `shop: CheckoutSteps needs a known step`, func() { CheckoutSteps(sig(Done+1), CheckoutStepsOptions{}) })
	refuses(t, `shop: OrderStatus needs a stage up to Delivered, got 4`, func() { OrderStatus(always(Delivered+1), OrderStatusOptions{}) })
	refuses(t, `shop: Returns reason "Gone" is not offered`,
		func() { Returns([]Product{lamp}, "USD", []string{"Late"}, sig(""), sig("Gone"), ReturnsOptions{}) })
	refuses(t, `shop: SortBar sort "Gone" is not a choice`, func() { SortBar(always(1), sig("Gone"), []string{"New"}, SortBarOptions{}) })
	refuses(t, `shop: Upsell "More" product "Desk lamp" needs an image and a unique name`,
		func() { Upsell("More", []Product{lamp, twin}, "USD", lists[string](), UpsellOptions{}) })
	refuses(t, `shop: money needs a currency and nonnegative value`, func() { ProductPrice(1, 0, "", ProductPriceOptions{}) })
}

// TestPicturesKeepTheirRatio shows products with small and large bitmaps.
func TestPicturesKeepTheirRatio(t *testing.T) {
	large := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 192, 192)))
	for name, tc := range map[string]struct {
		view func(img *ui.Bitmap)
		text string
		// top is how far down the text starts at least.
		top float32
	}{
		"ProductCard": {func(img *ui.Bitmap) {
			p := testProduct()
			p.Image = img
			ProductCard(always(p), "USD", sig(false), ProductCardOptions{})
		}, "Add to cart", 225},
		"ProductGallery": {func(img *ui.Bitmap) {
			ProductGallery([]ProductImage{{"a", img}}, sig("a"), ProductGalleryOptions{})
		}, "Image 1", 225},
		"Compare": {func(img *ui.Bitmap) {
			p, q := testProduct(), named("Mug", 24)
			p.Image, q.Image = img, img
			Compare([]Product{p, q}, []CompareSpec{}, "USD")
		}, "Mug", 60},
		"Upsell": {func(img *ui.Bitmap) {
			p := testProduct()
			p.Image = img
			Upsell("More", []Product{p}, "USD", lists[string](), UpsellOptions{})
		}, "Desk lamp", 300},
		"Recently": {func(img *ui.Bitmap) {
			p := testProduct()
			p.Image = img
			Recently("Recent", []Product{p}, "USD")
		}, "Desk lamp", 112},
	} {
		y := func(img *ui.Bitmap) float32 {
			tt := open(t, func() { ui.Column().Style(s.Width(300)).Children(func() { tc.view(img) }) }, 400, 700)
			return uitest.Find(t, tt, tc.text).Y
		}
		if small, big := y(bitmap()), y(large); small != big || small < tc.top {
			t.Errorf("%s: %q at %v under a small bitmap, %v under a large one, want both past %v", name, tc.text, small, big, tc.top)
		}
	}
}

func TestShopFiltersPriceReportsOnce(t *testing.T) {
	low, changed := sig(0.0), 0
	tt := open(t, func() {
		ShopFilters(low, sig(1000.0), []string{"A"}, lists[string](), sig(0), ShopFiltersOptions{}).OnChange(func() { changed++ })
	}, 500, 600)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if low.Peek() != 10 || changed != 1 {
		t.Errorf("one step made the price %v with %d changes, want 10 and 1", low.Peek(), changed)
	}
}

func TestCouponHearsEachTry(t *testing.T) {
	code, applied, changed := sig("BAD"), sig("KEPT"), 0
	var tries []bool
	tt := open(t, func() {
		o := CouponOptions{OnApply: func(valid bool) { tries = append(tries, valid) }}
		Coupon(code, []string{"SAVE"}, applied, o).OnChange(func() { changed++ })
	}, 500, 220)
	uitest.Click(t, tt, "Apply")
	holds(t, "applied after a refusal", applied, "KEPT")
	code.Set("SAVE")
	tt.Frame()
	uitest.Click(t, tt, "Apply")
	uitest.Click(t, tt, "Apply")
	holds(t, "applied", applied, "SAVE")
	if !slices.Equal(tries, []bool{false, true, true}) || changed != 1 {
		t.Errorf("tries %v with %d changes, want false, true, true and 1", tries, changed)
	}
}
