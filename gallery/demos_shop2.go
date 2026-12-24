package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/shop"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shopEntries2 = []Entry{
	{ID: 996, Name: "OrderStatus", Category: "shop", Summary: "Placed, packed, shipped, delivered track.", Demo: demoOrderStatus},
	{ID: 997, Name: "OrderCard", Category: "shop", Summary: "Number, date, total, status; cue Tap.", Demo: demoOrderCard},
	{ID: 998, Name: "Tracking", Category: "shop", Summary: "Carrier events on a line.", Demo: demoTracking},
	{ID: 999, Name: "Delivery", Category: "shop", Summary: "Speed options with dates and prices; cue Select.", Demo: demoDelivery},
	{ID: 1000, Name: "FreeShipping", Category: "shop", Summary: "Bar toward the free-shipping amount.", Demo: demoFreeShipping},
	{ID: 1001, Name: "Upsell", Category: "shop", Summary: "You may also like row; cue Pop.", Demo: demoUpsell},
	{ID: 1002, Name: "Recently", Category: "shop", Summary: "Recently viewed strip.", Demo: demoRecently},
	{ID: 1003, Name: "FlashSale", Category: "shop", Summary: "Sale header with a countdown.", Demo: demoFlashSale},
	{ID: 1004, Name: "GiftCard", Category: "shop", Summary: "Card face with amount and message.", Demo: demoGiftCard},
	{ID: 1005, Name: "Loyalty", Category: "shop", Summary: "Points, tier and bar to the next.", Demo: demoLoyalty},
	{ID: 1006, Name: "Bundle", Category: "shop", Summary: "Pick items for a bundle price; cue Toggle.", Demo: demoBundle},
	{ID: 1007, Name: "MiniCart", Category: "shop", Summary: "Popover of the cart; cue Open.", Demo: demoMiniCart},
	{ID: 1008, Name: "Receipt", Category: "shop", Summary: "Itemized receipt with a total.", Demo: demoShopReceipt},
	{ID: 1009, Name: "Returns", Category: "shop", Summary: "Items to return with reasons; cue Select.", Demo: demoReturns},
	{ID: 1010, Name: "Seller", Category: "shop", Summary: "Seller avatar, rating, follow; cue Toggle.", Demo: demoSeller},
	{ID: 1011, Name: "QandA", Category: "shop", Summary: "Questions with answers and ask; cue Send.", Demo: demoQandA},
	{ID: 1012, Name: "SizeGuide", Category: "shop", Summary: "Table of sizes in a popover; cue Open.", Demo: demoSizeGuide},
	{ID: 1013, Name: "Specs", Category: "shop", Summary: "Specification rows by group.", Demo: demoSpecs},
	{ID: 1014, Name: "StoreHours", Category: "shop", Summary: "Open now badge and week hours.", Demo: demoStoreHours},
	{ID: 1015, Name: "ThankYou", Category: "shop", Summary: "Order confirmed with number; check draws; cue Success.", Demo: demoThankYou},
}

func init() { register(shopEntries2...) }

// demoOrderDay is when the demo order was placed.
var demoOrderDay = time.Date(2026, 10, 20, 9, 12, 0, 0, time.Local)

func demoCartItems() []shop.CartItem {
	p := demoProducts()
	return []shop.CartItem{{Product: p[0], Quantity: 1}, {Product: p[1], Quantity: 2}, {Product: p[5], Quantity: 1}}
}

func demoShipped() shop.OrderStage { return shop.Shipped }

func demoOrderStatus(log func(string)) {
	dates := func() [4]string { return [4]string{"Oct 20", "Oct 21", "Oct 22", "Est. Oct 26"} }
	ui.Column().Style(s.Width(480)).Children(func() { shop.OrderStatus(demoShipped, shop.OrderStatusOptions{Dates: dates}) })
}

func demoOrderCard(log func(string)) {
	p := demoProducts()
	o := shop.OrderCardOptions{Images: []*ui.Bitmap{p[0].Image, p[1].Image, p[5].Image}}
	ui.Column().Style(s.Width(420)).Children(func() {
		shop.OrderCard("Order #NW-20417", demoOrderDay, 173, "USD", demoShipped, func() { log("opened order") }, o)
	})
}

func demoTracking(log func(string)) {
	at := func(day, hour, minute int) time.Time { return time.Date(2026, 10, day, hour, minute, 0, 0, time.Local) }
	events := []shop.TrackEvent{
		{ID: "picked", Label: "Picked up by carrier", Location: "Portland, OR", Time: at(21, 9, 12), Done: true},
		{ID: "departed", Label: "Departed sorting facility", Location: "Portland, OR", Time: at(21, 18, 40), Done: true},
		{ID: "arrived", Label: "Arrived at regional hub", Location: "Reno, NV", Time: at(22, 7, 5), Done: true},
		{ID: "out", Label: "Out for delivery", Location: "San Francisco, CA", Time: at(26, 8, 0)},
		{ID: "delivered", Label: "Delivered", Location: "San Francisco, CA", Time: at(26, 17, 0)},
	}
	ui.Column().Style(s.Width(420)).Children(func() { shop.Tracking(events, shop.TrackingOptions{}) })
}

func demoDelivery(log func(string)) {
	selected := ui.NewSignal("standard")
	choices := []shop.DeliveryOption{{ID: "standard", Name: "Standard", Date: "Arrives Thu, Oct 29"},
		{ID: "express", Name: "Express", Date: "Arrives Tue, Oct 27", Price: 12}, {ID: "next", Name: "Next day", Date: "Arrives Mon, Oct 26", Price: 24}}
	ui.Column().Style(s.Width(400)).Children(func() {
		shop.Delivery("Delivery speed", choices, "USD", selected, shop.DeliveryOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %d", shopPlace(choices, selected, func(it shop.DeliveryOption) string { return it.ID })))
		})
	})
}

func demoFreeShipping(log func(string)) {
	subtotal := ui.NewSignal(61.0)
	ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
		shop.FreeShipping(subtotal, 75, "USD", shop.FreeShippingOptions{})
		button.Outline("Add a mug", func() {
			subtotal.Set(subtotal.Peek() + 24)
			log(fmt.Sprintf("subtotal %.0f", subtotal.Peek()))
		})
	})
}

func demoUpsell(log func(string)) {
	added, p := ui.NewSignalFunc([]string(nil), nil), demoProducts()
	ui.Column().Style(s.Width(480)).Children(func() {
		shop.Upsell("You may also like", []shop.Product{p[1], p[5], p[3]}, "USD", added, shop.UpsellOptions{}).OnChange(func() {
			log(fmt.Sprintf("%d added", len(added.Peek())))
		})
	})
}

func demoRecently(log func(string)) {
	ui.Column().Style(s.Width(480)).Children(func() { shop.Recently("Recently viewed", demoProducts(), "USD") })
}

func demoFlashSale(log func(string)) {
	ends := ui.Current().Now().Add(2*time.Hour + 14*time.Minute)
	ui.Column().Style(s.Width(480)).Children(func() {
		shop.FlashSale("Autumn lighting sale", func() time.Time { return ends }, shop.FlashSaleOptions{Subtitle: "Up to 40% off lamps and pendants"})
	})
}

func demoGiftCard(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.GiftCard(50, "USD", "Happy housewarming! Pick something cozy for the new place.",
			shop.GiftCardOptions{From: "From Maya & Daniel", Code: "NW-GIFT-4821"})
	})
}

func demoLoyalty(log func(string)) {
	points, next := func() int { return 1240 }, func() int { return 260 }
	ui.Column().Style(s.Width(400)).Children(func() {
		shop.Loyalty(points, "Gold member", next, shop.LoyaltyOptions{NextTier: func() string { return "Platinum" }})
	})
}

func demoBundle(log func(string)) {
	p := demoProducts()
	items := []shop.Product{p[0], p[3], p[1]}
	selected := ui.NewSignalFunc([]string{p[0].ID, p[3].ID, p[1].ID}, nil)
	ui.Column().Style(s.Width(420)).Children(func() {
		shop.Bundle(items, selected, "USD", shop.BundleOptions{Off: 0.1}).OnChange(func() {
			log(fmt.Sprintf("%d selected", len(selected.Peek())))
		})
	})
}

func demoMiniCart(log func(string)) {
	open := ui.NewSignal(false)
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.MiniCart(demoCartItems(), "USD", open, shop.MiniCartOptions{}).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoShopReceipt(log func(string)) {
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.Receipt("NW-20417", demoCartItems(), "USD", shop.ReceiptOptions{Meta: "Oct 20, 2026 · Visa •••• 4242"})
	})
}

func demoReturns(log func(string)) {
	p, selected, reason := demoProducts(), ui.NewSignal("lamp"), ui.NewSignal("")
	items := []shop.Product{p[0], p[1], p[5]}
	reasons := []string{"Arrived damaged", "Wrong item", "No longer needed", "Better price elsewhere"}
	ui.Column().Style(s.Width(420)).Children(func() {
		shop.Returns(items, "USD", reasons, selected, reason, shop.ReturnsOptions{}).OnChange(func() {
			log(fmt.Sprintf("item %d reason %s", shopPlace(items, selected, func(it shop.Product) string { return it.ID }), reason.Peek()))
		})
	})
}

func demoSeller(log func(string)) {
	followed := ui.NewSignal(false)
	o := shop.SellerOptions{Meta: "12.4k sales · Ships from Portland, OR", Verified: true}
	ui.Column().Style(s.Width(420)).Children(func() {
		shop.Seller("Lumen Lighting", 4.8, followed, o).OnChange(func() { log(fmt.Sprintf("followed %v", followed.Peek())) })
	})
}

func demoQandA(log func(string)) {
	questions, draft := ui.NewSignalFunc([]shop.Question{
		{ID: "lock", Text: "Does the arm lock in place?", Answer: "Yes. The joints have friction locks and hold any angle."},
		{ID: "bulb", Text: "Can I use a smart bulb with it?"},
		{ID: "cord", Text: "How long is the cord?", Answer: "1.8 m, with an inline switch."},
	}, nil), ui.NewSignal("")
	last := len(questions.Peek())
	ui.Column().Style(s.Width(440)).Children(func() {
		shop.QandA(questions, draft, shop.QandAOptions{}).OnChange(func() {
			if n := len(questions.Peek()); n != last {
				last = n
				log(fmt.Sprintf("%d questions", n))
				return
			}
			log(fmt.Sprintf("draft %d chars", utf8.RuneCountInString(draft.Peek())))
		})
	})
}

func demoSizeGuide(log func(string)) {
	open := ui.NewSignal(false)
	rows := []shop.SizeRow{{ID: "xs", Size: "XS", Chest: "81–86 cm", Waist: "66–71 cm"}, {ID: "s", Size: "S", Chest: "86–91 cm", Waist: "71–76 cm"},
		{ID: "m", Size: "M", Chest: "96–101 cm", Waist: "81–86 cm"}, {ID: "l", Size: "L", Chest: "106–111 cm", Waist: "91–96 cm"},
		{ID: "xl", Size: "XL", Chest: "116–121 cm", Waist: "101–106 cm"}}
	ui.Column().Style(s.Width(360)).Children(func() {
		shop.SizeGuide(rows, open, shop.SizeGuideOptions{}).OnChange(func() { log(fmt.Sprintf("open %v", open.Peek())) })
	})
}

func demoSpecs(log func(string)) {
	groups := []shop.SpecGroup{
		{ID: "light", Name: "Light", Icon: "lightbulb", Rows: []shop.SpecRow{{ID: "brightness", Name: "Brightness", Value: "450 lm"},
			{ID: "color", Name: "Color temperature", Value: "2700–4000 K, three steps"}, {ID: "bulb", Name: "Bulb", Value: "Integrated LED, 6 W"}}},
		{ID: "size", Name: "Dimensions", Icon: "ruler", Rows: []shop.SpecRow{{ID: "height", Name: "Height", Value: "48 cm"},
			{ID: "reach", Name: "Arm reach", Value: "42 cm"}, {ID: "weight", Name: "Weight", Value: "2.1 kg"}}},
		{ID: "materials", Name: "Materials", Icon: "layers", Rows: []shop.SpecRow{{ID: "body", Name: "Body", Value: "Brass-plated steel"},
			{ID: "shade", Name: "Shade", Value: "Spun aluminum"}}},
	}
	ui.Column().Style(s.Width(440)).Children(func() { shop.Specs(groups) })
}

func demoStoreHours(log func(string)) {
	hours := []shop.DayHours{
		{Day: "Sunday", Open: "10:00", Close: "16:00"}, {Day: "Monday", Open: "09:00", Close: "18:00"},
		{Day: "Tuesday", Open: "09:00", Close: "18:00"}, {Day: "Wednesday"},
		{Day: "Thursday", Open: "09:00", Close: "20:00"}, {Day: "Friday", Open: "09:00", Close: "20:00"},
		{Day: "Saturday", Open: "10:00", Close: "18:00"},
	}
	now := time.Date(2026, 10, 23, 14, 30, 0, 0, time.Local)
	ui.Column().Style(s.Width(380)).Children(func() {
		shop.StoreHours(func() time.Time { return now }, hours, shop.StoreHoursOptions{})
	})
}

func demoThankYou(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		shop.ThankYou("NW-20417", shop.ThankYouOptions{
			Note: "A receipt is on its way to maya.chen@example.com. We'll email tracking once it ships."})
	})
}
