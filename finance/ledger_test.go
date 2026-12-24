package finance

import (
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestRowsKeepIdentityAcrossReorder(t *testing.T) {
	items := list(WatchItem{ID: "AAPL", Symbol: "AAPL", Price: 1, Points: []float64{1, 2}}, WatchItem{ID: "TSLA", Symbol: "TSLA", Price: 1, Points: []float64{2, 1}})
	sel := ui.NewSignal("")
	wt := show(t, func() { Watchlist(items, "USD", sel, WatchlistOptions{}) }, 500, 400)
	settles(t, wt)
	swapUnderPress(wt, rectOf(t, wt, "TSLA"), func() { items.Set([]WatchItem{items.Peek()[1], items.Peek()[0]}) })
	if sel.Peek() != "" {
		t.Errorf("watchlist chose the row that slid under the pointer: %q", sel.Peek())
	}
	bills, paid := list(Bill{ID: "Rent", Name: "Rent", Due: "Nov 1", Amount: 900}, Bill{ID: "Phone", Name: "Phone", Due: "Nov 4", Amount: 40}), list[string]()
	bt := show(t, func() { Bills(bills, paid, "USD", BillsOptions{}) }, 500, 400)
	settles(t, bt)
	swapUnderPress(bt, rectOf(t, bt, "Pay Phone"), func() { bills.Set([]Bill{bills.Peek()[1], bills.Peek()[0]}) })
	if len(paid.Peek()) != 0 {
		t.Errorf("bills paid the row that slid under the pointer: %v", paid.Peek())
	}
}

func TestBillsPayDownToAllPaid(t *testing.T) {
	bills, paid := list(Bill{ID: "Rent", Name: "Rent", Due: "Nov 1", Amount: 900}, Bill{ID: "Phone", Name: "Phone", Due: "Nov 4", Amount: 40}), list[string]()
	tt := show(t, func() { Bills(bills, paid, "USD", BillsOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 940.00") {
		t.Fatalf("due total %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Pay Rent")
	click(t, tt, "Pay Phone")
	settles(t, tt)
	if !slices.Equal(paid.Peek(), []string{"Rent", "Phone"}) || !tt.HasText("All bills paid") || !tt.HasText("USD 0.00") {
		t.Errorf("paid %v texts %q", paid.Peek(), tt.Texts())
	}
	if _, ok := tt.Find("Pay Rent"); ok {
		t.Error("a paid bill still offers Pay")
	}
	cues(t, before, sound.Success, sound.Success)
}

func TestCrossedBooksPanic(t *testing.T) {
	bids, asks := []BookLevel{{Price: 101, Amount: 1}}, testAsks()
	panics(t, "finance: OrderBook is crossed: best bid 101 meets best ask 101", func() { OrderBook(bids, asks, "USD", OrderBookOptions{}) })
	panics(t, "finance: Depth is crossed: best bid 101 meets best ask 101", func() { Depth(bids, asks, "USD", DepthOptions{}) })
}

func TestOrderBookShowsSpread(t *testing.T) {
	tt := show(t, func() { OrderBook(testLevels(), testAsks(), "USD", OrderBookOptions{}) }, 500, 500)
	settles(t, tt)
	if !tt.HasText("Spread USD 2.00") || !tt.HasText("USD 100.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestOrderTicketStopsBeforeTotalOverflows(t *testing.T) {
	quantity := ui.NewSignal(2)
	price := math.MaxFloat64 / 2.5
	tt := show(t, func() { OrderTicket(quantity, price, "USD", func() {}, func() {}, OrderTicketOptions{}) }, 500, 400)
	settles(t, tt)
	click(t, tt, "Increase")
	if quantity.Peek() != 2 {
		t.Errorf("quantity %d: the total would overflow", quantity.Peek())
	}
}

func TestPaymentRequestPaysOnce(t *testing.T) {
	paid := ui.NewSignal(false)
	tt := show(t, func() {
		PaymentRequest(42.5, "Daniel Okafor", "USD", paid, PaymentRequestOptions{})
	}, 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Pay")
	settles(t, tt)
	click(t, tt, "Paid")
	if !paid.Peek() || !tt.HasText("Daniel Okafor requests") {
		t.Errorf("paid %v texts %q", paid.Peek(), tt.Texts())
	}
	cues(t, before, sound.Success)
}

func TestTickerTapeItemsDoNotTouch(t *testing.T) {
	items := []TickerItem{{ID: "AAPL", Symbol: "AAPL", Price: 228.52, Change: 1.24}, {ID: "MSFT", Symbol: "MSFT", Price: 431.1, Change: -0.62}}
	tt := show(t, func() { TickerTape(items, "USD") }, 300, 120)
	tt.Frame()
	tt.Frame()
	change, next := rectOf(t, tt, "+1.24%"), rectOf(t, tt, "MSFT")
	if change.X+change.W > next.X {
		t.Errorf("change ends at %v past the next symbol at %v", change.X+change.W, next.X)
	}
}

func TestTransactionsGroupAndEmpty(t *testing.T) {
	rows := list(Transaction{ID: "Lyft", Merchant: "Lyft", Category: "Transport", Amount: -18.4, When: "Today"},
		Transaction{ID: "Payroll", Merchant: "Payroll", Category: "Salary", Amount: 4200, When: "Today"})
	tt := show(t, func() { Transactions(rows, "USD", TransactionsOptions{}) }, 500, 400)
	settles(t, tt)
	n := 0
	for _, s := range tt.Texts() {
		if s == "TODAY" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("day heading shown %d times in %q", n, tt.Texts())
	}
	rows.Set(nil)
	tt.Frame()
	if !tt.HasText("No transactions yet") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestPriceAlertBelowAtZero(t *testing.T) {
	active := ui.NewSignal(false)
	tt := show(t, func() {
		PriceAlert(Below, 10, 0, "USD", active, PriceAlertOptions{})
	}, 500, 200)
	settles(t, tt)
	if !active.Peek() || !tt.HasText("Price below USD 10.00") {
		t.Errorf("active %v texts %q", active.Peek(), tt.Texts())
	}
}

func TestNilRowsShowTheEmptyState(t *testing.T) {
	tt := show(t, func() {
		Transactions([]Transaction(nil), "USD", TransactionsOptions{})
		Receipts([]Receipt(nil), "USD", ReceiptsOptions{})
	}, 500, 500)
	if !tt.HasExactText("No transactions yet") || !tt.HasExactText("No receipts scanned") {
		t.Errorf("texts %q", tt.Texts())
	}
}
