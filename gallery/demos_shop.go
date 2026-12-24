package gallery

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/shop"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shopEntries = []Entry{
	{ID: 976, Name: "ProductCard", Category: "shop", Summary: "Image, name, price, add; image zooms; cue Pop.", Demo: demoProductCard},
	{ID: 977, Name: "ProductGallery", Category: "shop", Summary: "Main image and thumbs; cue Select.", Demo: demoProductGallery},
	{ID: 978, Name: "ProductPrice", Category: "shop", Summary: "Price, old price and saving badge.", Demo: demoProductPrice},
	{ID: 979, Name: "SaleBadge", Category: "shop", Summary: "-20% badge; wobbles in.", Demo: demoSaleBadge},
	{ID: 980, Name: "AddToCart", Category: "shop", Summary: "Adds with a fly-to-cart dot; cue Pop.", Demo: demoAddToCart},
	{ID: 981, Name: "CartIcon", Category: "shop", Summary: "Bag with a count that rolls.", Demo: demoCartIcon},
	{ID: 982, Name: "CartDrawer", Category: "shop", Summary: "Items, quantities, subtotal, checkout; cue Open.", Demo: demoCartDrawer},
	{ID: 983, Name: "CartRow", Category: "shop", Summary: "Image, name, quantity, remove; collapses out; cue Delete.", Demo: demoCartRow},
	{ID: 984, Name: "CheckoutSteps", Category: "shop", Summary: "Cart, shipping, payment, done; cue Tick.", Demo: demoCheckoutSteps},
	{ID: 985, Name: "OrderSummary", Category: "shop", Summary: "Lines, discounts, tax, total; total rolls.", Demo: demoOrderSummary},
	{ID: 986, Name: "Coupon", Category: "shop", Summary: "Code field that applies or errors; cue Success, Error.", Demo: demoCoupon},
	{ID: 987, Name: "Variants", Category: "shop", Summary: "Color and size selectors with stock; cue Select.", Demo: demoVariants},
	{ID: 988, Name: "Stock", Category: "shop", Summary: "In stock, low, out with dot.", Demo: demoStock},
	{ID: 989, Name: "Reviews", Category: "shop", Summary: "Average, bars per star and list.", Demo: demoReviews},
	{ID: 990, Name: "ReviewCard", Category: "shop", Summary: "Stars, author, text, helpful; cue Pop.", Demo: demoReviewCard},
	{ID: 991, Name: "Wishlist", Category: "shop", Summary: "Heart toggles saved; cue Toggle.", Demo: demoWishlist},
	{ID: 992, Name: "Compare", Category: "shop", Summary: "Products side by side with specs.", Demo: demoShopCompare},
	{ID: 993, Name: "Categories", Category: "shop", Summary: "Image tiles of categories; cue Tap.", Demo: demoCategories},
	{ID: 994, Name: "ShopFilters", Category: "shop", Summary: "Price range, brands, rating; cue Toggle.", Demo: demoShopFilters},
	{ID: 995, Name: "SortBar", Category: "shop", Summary: "Count and sort select; cue Select.", Demo: demoSortBar},
}

func init() { register(shopEntries...) }

// demoProducts is one home goods store's catalog.
func demoProducts() []shop.Product {
	shots := productShots()
	return []shop.Product{
		{ID: "lamp", Name: "Arc desk lamp", Brand: "Lumen & Co", Price: 89, OldPrice: 119, Stock: 6, Image: shots[0], Rating: 4.6, Reviews: 128},
		{ID: "mug", Name: "Stoneware mug", Brand: "Kiln Studio", Price: 24, Stock: 3, Image: shots[1], Rating: 4.8, Reviews: 412},
		{ID: "pendant", Name: "Globe pendant", Brand: "Lumen & Co", Price: 149, Stock: 12, Image: shots[2], Rating: 4.4, Reviews: 86},
		{ID: "tray", Name: "Oak desk tray", Brand: "Grain", Price: 42, OldPrice: 52, Stock: 20, Image: shots[3], Rating: 4.7, Reviews: 203},
		{ID: "cushion", Name: "Linen floor cushion", Brand: "Fold", Price: 58, Image: shots[4], Rating: 4.2, Reviews: 37},
		{ID: "vase", Name: "Glazed bud vase", Brand: "Kiln Studio", Price: 36, Stock: 9, Image: shots[5], Rating: 4.5, Reviews: 64},
	}
}

func demoShopProduct() shop.Product { return demoProducts()[0] }

// shopPlace is the place of the item with an ID.
func shopPlace[T any](list []T, picked *ui.Signal[string], id func(T) string) int {
	return slices.IndexFunc(list, func(it T) bool { return id(it) == picked.Peek() })
}

func demoProductCard(log func(string)) {
	added := ui.NewSignal(false)
	ui.Column().Style(s.Width(320)).Children(func() {
		shop.ProductCard(demoShopProduct, "USD", added, shop.ProductCardOptions{}).OnChange(func() { log("added") })
	})
}

func demoProductGallery(log func(string)) {
	shots, selected := productShots(), ui.NewSignal("front")
	images := []shop.ProductImage{{ID: "front", Image: shots[0]}, {ID: "side", Image: shots[6]}, {ID: "back", Image: shots[7]}}
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.ProductGallery(images, selected, shop.ProductGalleryOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %d", shopPlace(images, selected, func(it shop.ProductImage) string { return it.ID })))
		})
	})
}

func demoProductPrice(log func(string)) {
	ui.Column().Style(s.Width(320)).Children(func() { shop.ProductPrice(89, 119, "USD", shop.ProductPriceOptions{}) })
}

func demoSaleBadge(log func(string)) {
	ui.Row().Style(s.Width(320), s.Gap(12)).Children(func() {
		for _, off := range []int{10, 25, 40} {
			shop.SaleBadge(off, shop.SaleBadgeOptions{})
		}
	})
}

func demoAddToCart(log func(string)) {
	p := demoShopProduct()
	ui.Row().Style(s.Width(420), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Image(p.Image).Fit(ui.Cover).Style(s.Size(56, 56), s.Radius(8))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(p.Name).Style(s.FontWeight(s.Bold))
			typography.Money(p.Price, "USD")
		})
		shop.AddToCart("Add Arc desk lamp", func() { log("added") }, shop.AddToCartOptions{})
	})
}

func demoCartIcon(log func(string)) {
	count := ui.NewSignal(3)
	ui.Row().Style(s.Width(320), s.Gap(16), s.Align(s.Center)).Children(func() {
		shop.CartIcon(count.Get, shop.CartIconOptions{})
		button.Outline("Add item", func() {
			count.Set(count.Peek() + 1)
			log(fmt.Sprintf("count %d", count.Peek()))
		})
	})
}

func demoCartDrawer(log func(string)) {
	ui.Column().Style(s.Width(380)).Children(func() {
		shop.CartDrawer(demoCartItems(), "USD", func() { log("checkout") }, shop.CartDrawerOptions{})
	})
}

func demoCartRow(log func(string)) {
	item, removed := ui.NewSignal(shop.CartItem{Product: demoProducts()[1], Quantity: 1}), ui.NewSignal(false)
	report := func() { log(fmt.Sprintf("quantity %d removed %v", item.Peek().Quantity, removed.Peek())) }
	ui.Column().Style(s.Width(420)).Children(func() {
		ui.Show(removed, func() {
			button.Outline("Undo remove", func() {
				removed.Set(false)
				log("restored")
			})
		}, func() {
			shop.CartRow(item, "USD", func() {
				removed.Set(true)
				report()
			}, shop.CartRowOptions{}).OnChange(report)
		})
	})
}

func demoCheckoutSteps(log func(string)) {
	current := ui.NewSignal(shop.Shipping)
	ui.Column().Style(s.Width(480)).Children(func() {
		shop.CheckoutSteps(current, shop.CheckoutStepsOptions{}).OnChange(func() { log(fmt.Sprintf("step %d", current.Peek())) })
	})
}

func demoOrderSummary(log func(string)) {
	lines := []shop.SummaryLine{{ID: "subtotal", Label: "Subtotal", Amount: 207}, {ID: "sale", Label: "Spring sale", Amount: -31.05},
		{ID: "shipping", Label: "Shipping"}, {ID: "tax", Label: "Tax", Amount: 14.08}}
	ui.Column().Style(s.Width(320)).Children(func() { shop.OrderSummary(lines, "USD", shop.OrderSummaryOptions{}) })
}

func demoCoupon(log func(string)) {
	code, applied, last := ui.NewSignal("SPRING15"), ui.NewSignal(""), "SPRING15"
	o := shop.CouponOptions{OnApply: func(bool) { log(fmt.Sprintf("applied %v", applied.Peek() != "")) }}
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.Coupon(code, []string{"SPRING15", "WELCOME10"}, applied, o).OnChange(func() {
			if now := code.Peek(); now != last {
				last = now
				log(fmt.Sprintf("code %d chars", utf8.RuneCountInString(now)))
			}
		})
	})
}

func demoVariants(log func(string)) {
	color, size := ui.NewSignal(""), ui.NewSignal("medium")
	colors := []shop.VariantStock{{ID: "brass", Name: "Brass", Stock: 2, Swatch: s.RGB(196, 150, 80)},
		{ID: "black", Name: "Matte black", Stock: 8, Swatch: s.RGB(48, 48, 52)}, {ID: "white", Name: "Opal white", Swatch: s.RGB(236, 234, 226)}}
	sizes := []shop.VariantStock{{ID: "small", Name: "Small", Stock: 4}, {ID: "medium", Name: "Medium", Stock: 12}, {ID: "large", Name: "Large"}}
	id := func(v shop.VariantStock) string { return v.ID }
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.Variants(colors, sizes, color, size, shop.VariantsOptions{}).OnChange(func() {
			log(fmt.Sprintf("color %d size %d", shopPlace(colors, color, id), shopPlace(sizes, size, id)))
		})
	})
}

func demoStock(log func(string)) {
	ui.Column().Style(s.Width(320), s.Gap(10)).Children(func() {
		for _, n := range []int{24, 3, 0} {
			shop.Stock(func() int { return n }, shop.StockOptions{})
		}
	})
}

func demoReviews(log func(string)) {
	reviews := []shop.Review{
		{ID: "1", Rating: 5, Author: "Maya Chen", Title: "Perfect reading light", Text: "The arm holds any angle and the warm setting is easy on the eyes.", Helpful: 14},
		{ID: "2", Rating: 5, Author: "Daniel Okafor", Text: "Heavier than it looks, in a good way. The brass matches my shelf."},
		{ID: "3", Rating: 4, Author: "Priya Raman", Text: "Lovely light. It sits a little high for a small desk."},
		{ID: "4", Rating: 2, Author: "Sofia Rossi", Title: "Switch feels cheap", Text: "The switch wobbled after a month."},
	}
	ui.Column().Style(s.Width(480)).Children(func() { shop.Reviews(reviews, shop.ReviewsOptions{}) })
}

func demoReviewCard(log func(string)) {
	helpful := ui.NewSignal(false)
	review := shop.Review{ID: "1", Rating: 5, Author: "Maya Chen", Title: "Perfect reading light",
		Text: "The arm holds any angle and the warm setting is easy on the eyes late at night. Worth every cent.", Helpful: 14}
	ui.Column().Style(s.Width(400)).Children(func() {
		shop.ReviewCard(func() shop.Review { return review }, helpful, shop.ReviewCardOptions{}).OnChange(func() { log("helpful") })
	})
}

func demoWishlist(log func(string)) {
	p := demoProducts()
	ui.Column().Style(s.Width(380), s.Gap(8)).Children(func() {
		for i, product := range []shop.Product{p[0], p[5], p[2]} {
			saved := ui.NewSignal(i == 1)
			shop.Wishlist(func() shop.Product { return product }, "USD", saved, shop.WishlistOptions{}).OnChange(func() {
				log(fmt.Sprintf("saved %d %v", i, saved.Peek()))
			})
		}
	})
}

func demoShopCompare(log func(string)) {
	shots := productShots()
	products := []shop.Product{demoShopProduct(),
		{ID: "task", Name: "Matte task lamp", Brand: "Northlight", Price: 69, Stock: 14, Image: shots[6], Rating: 4.3, Reviews: 54},
		{ID: "opal", Name: "Opal desk lamp", Brand: "Hale", Price: 99, Stock: 7, Image: shots[7], Rating: 4.5, Reviews: 210}}
	specs := []shop.CompareSpec{
		{ID: "brightness", Name: "Brightness", Values: []string{"450 lm", "380 lm", "520 lm"}},
		{ID: "color", Name: "Color temp", Values: []string{"2700–4000 K", "3000 K", "2700–6500 K"}},
		{ID: "dimmable", Name: "Dimmable", Values: []string{"Yes", "No", "Yes"}},
		{ID: "material", Name: "Material", Values: []string{"Brass", "Steel", "Aluminum"}},
		{ID: "warranty", Name: "Warranty", Values: []string{"2 years", "2 years", "2 years"}},
	}
	ui.Column().Style(s.Width(520)).Children(func() { shop.Compare(products, specs, "USD") })
}

func demoCategories(log func(string)) {
	shots, selected := productShots(), ui.NewSignal("lighting")
	categories := []shop.Category{{ID: "lighting", Name: "Lighting", Image: shots[0], Count: 124}, {ID: "tableware", Name: "Tableware", Image: shots[1], Count: 86},
		{ID: "ceiling", Name: "Ceiling", Image: shots[2], Count: 42}, {ID: "desks", Name: "Desks", Image: shots[3], Count: 57},
		{ID: "textiles", Name: "Textiles", Image: shots[4], Count: 38}, {ID: "decor", Name: "Decor", Image: shots[5], Count: 73}}
	ui.Column().Style(s.Width(480)).Children(func() {
		shop.Categories(categories, selected, shop.CategoriesOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %d", shopPlace(categories, selected, func(it shop.Category) string { return it.ID })))
		})
	})
}

func demoShopFilters(log func(string)) {
	low, high, rating := ui.NewSignal(40.0), ui.NewSignal(320.0), ui.NewSignal(4)
	chosen := ui.NewSignalFunc([]string{"Lumen & Co"}, nil)
	brands := []string{"Lumen & Co", "Kiln Studio", "Fold", "Grain"}
	ui.Column().Style(s.Width(320)).Children(func() {
		shop.ShopFilters(low, high, brands, chosen, rating, shop.ShopFiltersOptions{Max: 500, Step: 5}).OnChange(func() {
			log(fmt.Sprintf("rating %d brands %d", rating.Peek(), len(chosen.Peek())))
		})
	})
}

func demoSortBar(log func(string)) {
	sort := ui.NewSignal("Featured")
	choices := []string{"Featured", "Price: low to high", "Price: high to low", "Top rated", "Newest"}
	ui.Column().Style(s.Width(480)).Children(func() {
		shop.SortBar(func() int { return 128 }, sort, choices, shop.SortBarOptions{}).OnChange(func() { log("sort " + sort.Peek()) })
	})
}
