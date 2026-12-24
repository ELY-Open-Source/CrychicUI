package shop

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
)

func TestProductCard(t *testing.T) {
	added := sig(false)
	tt := open(t, func() { ProductCard(always(testProduct()), "USD", added, ProductCardOptions{}) }, 300, 600)
	clicked(t, tt, "Add to cart", sound.Pop)
	holds(t, "added", added, true)
}

func TestProductGallery(t *testing.T) {
	selected := sig("a")
	tt := open(t, func() {
		ProductGallery([]ProductImage{{"a", bitmap()}, {"b", bitmap()}}, selected, ProductGalleryOptions{})
	}, 500, 500)
	clicked(t, tt, "Image 2", sound.Select)
	holds(t, "selected", selected, "b")
}

func TestProductPrice(t *testing.T) {
	tt := open(t, func() { ProductPrice(80, 100, "USD", ProductPriceOptions{}) }, 400, 180)
	shows(t, tt, "20% off", "USD 80.00")
}

func TestSaleBadge(t *testing.T) {
	shows(t, open(t, func() { SaleBadge(20, SaleBadgeOptions{}) }, 200, 120), "-20%")
}

func TestAddToCart(t *testing.T) {
	added := 0
	tt := open(t, func() { AddToCart("Add", func() { added++ }, AddToCartOptions{}) }, 400, 180)
	clicked(t, tt, "Add", sound.Pop)
	if added != 1 {
		t.Errorf("added %d times", added)
	}
}

func TestAddToCartReplay(t *testing.T) {
	tt := open(t, func() { AddToCart("Add", func() {}, AddToCartOptions{}) }, 400, 180)
	r := uitest.Find(t, tt, "Add")
	x, y := int(r.X+r.W-4), int(r.Y+4)
	// The click leaves the pointer hovering, so compare hovered.
	tt.MoveTo(middleOf(r))
	uitest.Rests(t, tt, "hover")
	before := tt.Image().RGBAAt(x, y)
	uitest.Click(t, tt, "Add")
	tt.Advance(flightTime + time.Second)
	if got := tt.Image().RGBAAt(x, y); got != before {
		t.Errorf("flight remains after completion: got %v want %v", got, before)
	}
	uitest.Click(t, tt, "Add")
	uitest.Settles(t, tt, "second flight")
}

func TestCartIcon(t *testing.T) {
	shows(t, open(t, func() { CartIcon(always(3), CartIconOptions{}) }, 200, 120), "3")
}
