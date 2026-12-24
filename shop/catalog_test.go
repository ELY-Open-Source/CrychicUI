package shop

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
)

func TestReviews(t *testing.T) {
	tt := open(t, func() { Reviews(testReviews(), ReviewsOptions{}) }, 500, 450)
	shows(t, tt, "4.0", "2 reviews", "Great")
}

func TestReviewCard(t *testing.T) {
	helpful := sig(false)
	tt := open(t, func() { ReviewCard(always(testReviews()[0]), helpful, ReviewCardOptions{}) }, 500, 250)
	clicked(t, tt, "Helpful (2)", sound.Pop)
	holds(t, "helpful", helpful, true)
	shows(t, tt, "Helpful (3)")
}

func TestReviewCardOverflow(t *testing.T) {
	helpful, review := sig(false), testReviews()[0]
	review.Helpful = math.MaxInt
	tt := open(t, func() { ReviewCard(always(review), helpful, ReviewCardOptions{}) }, 500, 250)
	label := fmt.Sprintf("Helpful (%d)", math.MaxInt)
	clicked(t, tt, label)
	holds(t, "helpful", helpful, false)
	shows(t, tt, label)
}

func TestWishlist(t *testing.T) {
	saved := sig(false)
	tt := open(t, func() { Wishlist(always(testProduct()), "USD", saved, WishlistOptions{}) }, 500, 180)
	clicked(t, tt, "Save", sound.Toggle)
	holds(t, "saved", saved, true)
}

func TestCompare(t *testing.T) {
	products := []Product{testProduct(), named("Floor lamp", 80)}
	specs := []CompareSpec{{"m", "Material", []string{"Wood", "Metal"}}}
	tt := open(t, func() { Compare(products, specs, "USD") }, 500, 300)
	shows(t, tt, "Floor lamp", "Metal")
}

func TestCategories(t *testing.T) {
	selected := sig("")
	categories := []Category{{ID: "l", Name: "Lighting", Image: bitmap()}, {ID: "d", Name: "Desks", Image: bitmap()}}
	tt := open(t, func() { Categories(categories, selected, CategoriesOptions{}) }, 500, 350)
	clicked(t, tt, "Desks", sound.Tap)
	holds(t, "selected", selected, "d")
}

func TestShopFilters(t *testing.T) {
	chosen, rating := lists[string](), sig(0)
	tt := open(t, func() {
		ShopFilters(sig(0.0), sig(1000.0), []string{"A", "B"}, chosen, rating, ShopFiltersOptions{})
	}, 500, 600)
	clicked(t, tt, "B", sound.Toggle)
	clicked(t, tt, "4 stars", sound.Toggle)
	chose(t, "chosen", chosen, "B")
	holds(t, "rating", rating, 4)
}

func TestShopFiltersRatingVisible(t *testing.T) {
	rating := sig(1)
	tt := open(t, func() {
		ShopFilters(sig(0.0), sig(1000.0), []string{"A"}, lists[string](), rating, ShopFiltersOptions{})
	}, 500, 600)
	before := bytes.Clone(tt.Image().Pix)
	rating.Set(4)
	tt.Advance(2 * time.Second)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("rating selection is not visible")
	}
}

func TestShopFiltersCopy(t *testing.T) {
	tt := open(t, func() {
		ShopFilters(sig(0.0), sig(1000.0), []string{"A"}, lists[string](), sig(0), ShopFiltersOptions{Stars: "%d stars minimum"})
	}, 500, 600)
	if _, ok := tt.Find("4 stars minimum"); !ok {
		t.Errorf("custom rating label missing in %q", tt.Texts())
	}
}

func TestSortBar(t *testing.T) {
	sort := sig("Featured")
	tt := open(t, func() { SortBar(always(2), sort, []string{"Featured", "Price"}, SortBarOptions{}) }, 500, 240)
	clicked(t, tt, "Sort by")
	tt.Advance(time.Second)
	clicked(t, tt, "Price", sound.Select)
	holds(t, "sort", sort, "Price")
	shows(t, tt, "2 products")
}
