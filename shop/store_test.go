package shop

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStorePicksKeepIdentityAcrossReorder(t *testing.T) {
	choices, sel := lists(DeliveryOption{"s", "Standard", "Fri", 0}, DeliveryOption{"e", "Express", "Tue", 12}), sig("s")
	dt := open(t, func() { Delivery("Speed", choices, "USD", sel, DeliveryOptions{}) }, 500, 400)
	swapUnderPress(dt, uitest.Find(t, dt, "Express"), func() { turn(choices) })
	holds(t, "delivery that slid under the pointer", sel, "s")

	items, picked := lists(named("Lamp", 80), named("Tray", 40)), lists[string]()
	bt := open(t, func() { Bundle(items, picked, "USD", BundleOptions{}) }, 500, 500)
	swapUnderPress(bt, uitest.Find(t, bt, "Tray"), func() { turn(items) })
	chose(t, "bundle item that slid under the pointer", picked)

	goods, reasons, item, reason := lists(named("Lamp", 80), named("Tray", 40)), lists("Damaged", "Late"), sig(""), sig("")
	rt := open(t, func() { Returns(goods, "USD", reasons, item, reason, ReturnsOptions{}) }, 500, 500)
	swapUnderPress(rt, uitest.Find(t, rt, "Tray"), func() { turn(goods) })
	swapUnderPress(rt, uitest.Find(t, rt, "Late"), func() { turn(reasons) })
	holds(t, "return that slid under the pointer", item, "")
	holds(t, "reason that slid under the pointer", reason, "")

	related, added := lists(named("Mug", 24), named("Vase", 36)), lists[string]()
	ut := open(t, func() { Upsell("More", related, "USD", added, UpsellOptions{}) }, 500, 500)
	swapUnderPress(ut, uitest.Find(t, ut, "Add Vase"), func() { turn(related) })
	chose(t, "upsell card that slid under the pointer", added)
}

func TestUpsellAddsOnce(t *testing.T) {
	added := lists[string]()
	tt := open(t, func() { Upsell("More", []Product{named("Mug", 24)}, "USD", added, UpsellOptions{}) }, 260, 500)
	clicked(t, tt, "Add Mug", sound.Pop)
	clicked(t, tt, "Added Mug")
	chose(t, "added", added, "Mug")
}

func TestStoreHoursNextChange(t *testing.T) {
	hours := []DayHours{{Day: "Sun"}, {"Mon", "09:00", "18:00"}, {Day: "Tue"}, {Day: "Wed"},
		{"Thu", "09:00", "17:00"}, {"Fri", "22:00", "02:00"}, {Day: "Sat"}}
	now := sig(time.Date(2026, 10, 21, 12, 0, 0, 0, time.UTC))
	tt := open(t, func() { StoreHours(now.Get, hours, StoreHoursOptions{}) }, 500, 450)
	for _, tc := range []struct {
		day, hour int
		want      string
	}{
		{21, 12, "Opens Thu at 09:00"}, // Wednesday
		{22, 7, "Opens Thu at 09:00"},  // Thursday morning
		{22, 10, "Closes at 17:00"},
		{24, 1, "Closes at 02:00"}, // Friday's late shift
		{24, 3, "Opens Mon at 09:00"},
	} {
		now.Set(time.Date(2026, 10, tc.day, tc.hour, 0, 0, 0, time.UTC))
		tt.Frame()
		shows(t, tt, tc.want)
	}
}

func TestBundleSavesOnlyWithTwo(t *testing.T) {
	items, picked := []Product{named("Lamp", 80), named("Tray", 40)}, lists("Lamp", "Tray")
	tt := open(t, func() { Bundle(items, picked, "USD", BundleOptions{Off: 0.1}) }, 500, 500)
	shows(t, tt, "Save USD 12.00", "USD 108.00")
	uitest.Click(t, tt, "Tray")
	uitest.Rests(t, tt, "smaller bundle")
	shows(t, tt, "USD 80.00")
	hides(t, tt, "Save")
}

func TestGiftCardShowsLastFourOfCode(t *testing.T) {
	tt := open(t, func() {
		GiftCard(50, "USD", "Enjoy", GiftCardOptions{From: "From Maya", Code: "NW-GIFT-4821"})
	}, 400, 300)
	shows(t, tt, "•••• 4821", "From Maya")
	hides(t, tt, "NW-GIFT")
}

func TestLoyaltyTopTier(t *testing.T) {
	tt := open(t, func() {
		Loyalty(always(5000), "Platinum", always(0), LoyaltyOptions{NextTier: always("None")})
	}, 500, 250)
	shows(t, tt, "Top tier reached")
	hides(t, tt, "None")
}

func TestMiniCartCountsAndEmpties(t *testing.T) {
	big := testProduct()
	big.Stock = math.MaxInt
	items := lists(CartItem{big, math.MaxInt}, CartItem{named("Mug", 24), 1})
	tt := open(t, func() { MiniCart(items, "USD", sig(true), MiniCartOptions{}) }, 500, 500)
	shows(t, tt, "9223372036854775808")
	items.Set(nil)
	uitest.Rests(t, tt, "emptied cart")
	shows(t, tt, "Your cart is empty")
}

func TestDeliveryReadsFreeAndOrderCardCountsMore(t *testing.T) {
	dt := open(t, func() {
		Delivery("Speed", []DeliveryOption{{"s", "Standard", "Fri", 0}}, "USD", sig("s"), DeliveryOptions{Free: "No charge"})
	}, 500, 200)
	shows(t, dt, "No charge")
	hides(t, dt, "USD 0.00")
	img := bitmap()
	ot := open(t, func() {
		OrderCard("Order 1", time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC), 10, "USD", always(Packed), func() {},
			OrderCardOptions{Images: []*ui.Bitmap{img, img, img, img, img, img}})
	}, 500, 300)
	shows(t, ot, "+2", "Oct 20, 2026", "Packed")
}

func TestTrackingNeedsDoneEventsFirst(t *testing.T) {
	events := []TrackEvent{{ID: "s", Label: "Shipped", Location: "Reno"}, {ID: "p", Label: "Packed", Location: "Reno", Done: true}}
	refuses(t, `shop: Tracking event "Packed" needs text, a location, and done events first`, func() { Tracking(events, TrackingOptions{}) })
}

func TestFlashSaleTilesTickAndEnd(t *testing.T) {
	tt := uitest.Open(t, uitest.Padded(saleIn(3*time.Second+500*time.Millisecond)), 500, 200)
	shows(t, tt, "04")
	tt.Advance(time.Second)
	shows(t, tt, "03")
	tt.Advance(3 * time.Second)
	shows(t, tt, "Sale ended")
}

func TestFlashSaleFarDeadlineStaysPositive(t *testing.T) {
	ends := time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)
	tt := uitest.Open(t, uitest.Padded(func() { FlashSale("Sale", always(ends), FlashSaleOptions{}) }), 600, 200)
	for _, text := range tt.Texts() {
		if strings.HasPrefix(text, "-") {
			t.Fatalf("negative tile %q in %q", text, tt.Texts())
		}
	}
}

func TestStoreHoursRejectsOverlap(t *testing.T) {
	for _, close := range []string{"12:00", "09:00"} {
		hours := []DayHours{{Day: "Sun"}, {Day: "Mon"}, {Day: "Tue"}, {Day: "Wed"}, {Day: "Thu"},
			{"Fri", "22:00", close}, {"Sat", "09:00", "18:00"}}
		refuses(t, `shop: StoreHours "Fri" runs past "Sat" opening`, func() { StoreHours(time.Now, hours, StoreHoursOptions{}) })
	}
}

// reaches scrolls a popover list until its last row shows.
func reaches(t *testing.T, tt *ui.Tester, first, last string) {
	t.Helper()
	at := middleOf(uitest.Find(t, tt, first))
	for range 8 {
		tt.Scroll(at, 0, 400)
		tt.Advance(500 * time.Millisecond)
	}
	if l, ok := tt.Find(last); !ok || l.H == 0 {
		t.Errorf("%q out of reach: %v", last, l)
	}
}

func TestLongPopoversScroll(t *testing.T) {
	var items []CartItem
	var rows []SizeRow
	var choices []string
	for i := 1; i <= 40; i++ {
		items = append(items, CartItem{named(fmt.Sprintf("Item %02d", i), 10), 1})
		size := fmt.Sprintf("S%02d", i)
		rows = append(rows, SizeRow{size, size, "90 cm", "80 cm"})
		choices = append(choices, fmt.Sprintf("Choice %02d", i))
	}
	mt := open(t, func() { MiniCart(items, "USD", sig(true), MiniCartOptions{}) }, 500, 600)
	reaches(t, mt, "Item 01", "Item 40")
	st := open(t, func() { SizeGuide(rows, sig(true), SizeGuideOptions{}) }, 500, 600)
	reaches(t, st, "S01", "S40")
	bt := open(t, func() { SortBar(always(9), sig("Choice 01"), choices, SortBarOptions{}) }, 500, 600)
	uitest.Click(t, bt, "Sort by")
	bt.Advance(time.Second)
	reaches(t, bt, "Choice 02", "Choice 40")
}

func TestReturnReasonFits(t *testing.T) {
	long := "The shade arrived cracked and the arm was bent, so I would like a full refund please"
	tt := open(t, func() {
		ui.Column().Style(s.Width(400)).Children(func() {
			Returns([]Product{named("Lamp", 80)}, "USD", []string{"Damaged", long}, sig(""), sig(""), ReturnsOptions{})
		})
	}, 600, 500)
	if r := uitest.Find(t, tt, long); r.X+r.W > 411 {
		t.Errorf("long reason ends at %v past 410", r.X+r.W)
	}
}

func TestMiniCartBadgeCaps(t *testing.T) {
	big := testProduct()
	big.Stock = math.MaxInt
	tt := open(t, func() { MiniCart([]CartItem{{big, 120}}, "USD", sig(false), MiniCartOptions{}) }, 500, 500)
	uitest.Find(t, tt, "99+")
	hides(t, tt, "120")
	uitest.Click(t, tt, "Cart")
	uitest.Rests(t, tt, "panel")
	shows(t, tt, "120")
}

func TestAskAnswersHover(t *testing.T) {
	tt := open(t, func() { QandA(lists[Question](), sig("Is it dimmable?"), QandAOptions{}) }, 500, 300)
	before := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(middleOf(uitest.Find(t, tt, "Ask")))
	uitest.Rests(t, tt, "hover")
	if bytes.Equal(before, tt.Image().Pix) {
		t.Error("hovering Ask changed nothing")
	}
}
