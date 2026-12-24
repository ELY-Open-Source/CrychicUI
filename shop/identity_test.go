package shop

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// swapUnderPress presses at r, reorders, then releases there.
func swapUnderPress(tt *ui.Tester, r ui.Rect, swap func()) {
	at := middleOf(r)
	tt.Press(at, 0)
	tt.Frame()
	swap()
	tt.Advance(time.Second)
	tt.Release(at)
	tt.Frame()
}

// dark is an opaque dark bitmap, visible wherever drawn.
func dark() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := range img.Pix {
		img.Pix[i] = 40 + 215*uint8(i%4/3)
	}
	return ui.NewBitmap(img)
}

func TestPicksKeepIdentityAcrossReorder(t *testing.T) {
	cats := lists(Category{ID: "l", Name: "Lighting", Image: bitmap()}, Category{ID: "d", Name: "Desks", Image: bitmap()})
	sel := sig("")
	ct := open(t, func() { Categories(cats, sel, CategoriesOptions{}) }, 500, 350)
	swapUnderPress(ct, uitest.Find(t, ct, "Desks"), func() { turn(cats) })
	holds(t, "category that slid under the pointer", sel, "")

	brands, chosen := lists("Lumen & Co", "Fold"), lists[string]()
	ft := open(t, func() { ShopFilters(sig(0.0), sig(1000.0), brands, chosen, sig(0), ShopFiltersOptions{}) }, 500, 600)
	swapUnderPress(ft, uitest.Find(t, ft, "Fold"), func() { turn(brands) })
	chose(t, "brand that slid under the pointer", chosen)

	choices, sort := lists("Featured", "Newest", "Top rated"), sig("Featured")
	st := open(t, func() { SortBar(always(9), sort, choices, SortBarOptions{}) }, 500, 400)
	uitest.Click(t, st, "Sort by")
	st.Advance(time.Second)
	swapUnderPress(st, uitest.Find(t, st, "Top rated"), func() { choices.Set([]string{"Featured", "Top rated", "Newest"}) })
	holds(t, "sort that slid under the pointer", sort, "Featured")

	images, selected := lists(ProductImage{"a", bitmap()}, ProductImage{"b", bitmap()}), sig("a")
	gt := open(t, func() { ProductGallery(images, selected, ProductGalleryOptions{}) }, 500, 500)
	swapUnderPress(gt, uitest.Find(t, gt, "Image 2"), func() { turn(images) })
	holds(t, "thumbnail that slid under the pointer", selected, "a")
}

func TestActionsKeepFocusAsOptionalRowsAppear(t *testing.T) {
	branded, plain, titled := testProduct(), testProduct(), testReviews()[0]
	branded.Brand, plain.Image, titled.Title = "Lumen & Co", nil, "Great lamp"
	for _, tc := range []struct {
		name, action string
		view         func(on func() bool)
	}{
		{"ProductCard", "Add to cart", func(on func() bool) {
			ProductCard(pick(on, branded, testProduct()), "USD", sig(false), ProductCardOptions{})
		}},
		{"ReviewCard", "Helpful (2)", func(on func() bool) {
			ReviewCard(pick(on, titled, testReviews()[0]), sig(false), ReviewCardOptions{})
		}},
		{"Wishlist", "Save", func(on func() bool) {
			Wishlist(pick(on, testProduct(), plain), "USD", sig(false), WishlistOptions{})
		}},
	} {
		on := sig(false)
		tt := open(t, func() { tc.view(on.Get) }, 300, 600)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused(tc.action) {
			t.Fatalf("%s: Tab did not reach %q", tc.name, tc.action)
		}
		on.Set(true)
		tt.Frame()
		if !tt.Focused(tc.action) {
			t.Errorf("%s: %q lost focus when the optional row appeared", tc.name, tc.action)
		}
	}
}

func TestSortBarChangesOnlyOnNewSort(t *testing.T) {
	sort, changed := sig("Featured"), 0
	tt := open(t, func() {
		SortBar(always(9), sort, []string{"Featured", "Newest"}, SortBarOptions{}).OnChange(func() { changed++ })
	}, 500, 400)
	for _, name := range []string{"Sort by", "Featured"} {
		if name == "Featured" {
			// The bar shows the sort too; click the menu's.
			r := uitest.Find(t, tt, "Newest")
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y - r.H/2})
		} else {
			uitest.Click(t, tt, name)
		}
		tt.Advance(time.Second)
	}
	if _, ok := tt.Find("Newest"); changed != 0 || ok {
		t.Errorf("keeping the sort reported %d changes, menu open %v", changed, ok)
	}
	uitest.Click(t, tt, "Sort by")
	tt.Advance(time.Second)
	uitest.Click(t, tt, "Newest")
	holds(t, "sort", sort, "Newest")
	if changed != 1 {
		t.Errorf("a new sort reported %d changes", changed)
	}
}

func TestProductGalleryScrollsToEveryThumbnail(t *testing.T) {
	var images []ProductImage
	for i := range 8 {
		images = append(images, ProductImage{fmt.Sprint(i + 1), bitmap()})
	}
	selected := sig("1")
	tt := open(t, func() {
		ui.Column().Style(s.Width(340)).Children(func() { ProductGallery(images, selected, ProductGalleryOptions{}) })
	}, 600, 600)
	tt.Scroll(middleOf(uitest.Find(t, tt, "Image 1")), 800, 0)
	uitest.Rests(t, tt, "scroll")
	if last := uitest.Find(t, tt, "Image 8"); last.W == 0 || last.X+last.W > 351 {
		t.Fatalf("last thumbnail out of reach: %v", last)
	}
	uitest.Click(t, tt, "Image 8")
	holds(t, "selected", selected, "8")
}

func TestPricesWithoutSaleOrTinySaving(t *testing.T) {
	tt := open(t, func() { ProductPrice(24, 0, "USD", ProductPriceOptions{}) }, 400, 180)
	shows(t, tt, "USD 24.00")
	hides(t, tt, "off", "save")
	tt = open(t, func() { ProductPrice(99.9, 100, "USD", ProductPriceOptions{}) }, 400, 180)
	shows(t, tt, "You save USD 0.10")
	hides(t, tt, "% off")
	if got := percentOff(80, 100); got != 20 {
		t.Errorf("percentOff(80, 100) = %d", got)
	}
	if got := percentOff(8e307, 1e308); got != 20 {
		t.Errorf("percentOff(8e307, 1e308) = %d", got)
	}
}

func TestCartDrawerCountsPastInt(t *testing.T) {
	big := testProduct()
	big.Stock = math.MaxInt
	items := []CartItem{{big, math.MaxInt}, {named("Mug", 80), 1}}
	tt := open(t, func() { CartDrawer(items, "USD", func() {}, CartDrawerOptions{}) }, 500, 600)
	shows(t, tt, fmt.Sprint(uint64(math.MaxInt)+1))
	if strings.Contains(strings.Join(tt.Texts(), " "), "-9") {
		t.Errorf("a negative count in %q", tt.Texts())
	}
}

func TestCheckoutStepsAnswerHover(t *testing.T) {
	tt := open(t, func() { CheckoutSteps(sig(Cart), CheckoutStepsOptions{}) }, 500, 200)
	before := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(middleOf(uitest.Find(t, tt, "Payment")))
	tt.Frame()
	uitest.Settles(t, tt, "hovered step")
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("hovering a step changed nothing")
	}
}

func TestCategoryTilesArriveStaggered(t *testing.T) {
	var cats []Category
	for _, n := range []string{"Lighting", "Tableware", "Ceiling", "Desks", "Textiles", "Decor"} {
		cats = append(cats, Category{ID: n, Name: n, Image: bitmap()})
	}
	view := func() { Categories(cats, sig(""), CategoriesOptions{}) }
	settled := open(t, view, 500, 400)
	tt := uitest.Open(t, uitest.Padded(view), 500, 400)
	tt.Advance(210 * time.Millisecond)
	now, end := tt.Image(), settled.Image()
	same := func(name string) bool {
		r := uitest.Find(t, settled, name)
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if now.RGBAAt(x, y) != end.RGBAAt(x, y) {
					return false
				}
			}
		}
		return true
	}
	if !same("Lighting") || same("Decor") {
		t.Errorf("at 210ms first tile settled %v, last tile settled %v; want true, false", same("Lighting"), same("Decor"))
	}
}

func TestGalleryThumbsWaitForTheirArrival(t *testing.T) {
	images := []ProductImage{{"a", dark()}, {"b", dark()}, {"c", dark()}}
	view := func() { ProductGallery(images, sig("a"), ProductGalleryOptions{}) }
	at := middleOf(uitest.Find(t, open(t, view, 500, 500), "Image 3"))
	pixel := func(tt *ui.Tester) any { return tt.Image().RGBAAt(int(at.X), int(at.Y)) }
	blank := pixel(uitest.Open(t, func() {}, 500, 500))
	tt := uitest.Open(t, uitest.Padded(view), 500, 500)
	tt.Advance(20 * time.Millisecond)
	if got := pixel(tt); got != blank {
		t.Errorf("third thumbnail shows before its delay: %v, blank %v", got, blank)
	}
	tt.Advance(2 * time.Second)
	if pixel(tt) == blank {
		t.Error("third thumbnail never arrived")
	}
}
