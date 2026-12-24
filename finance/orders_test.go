package finance

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestOrderTicket(t *testing.T) {
	quantity, bought, sold := ui.NewSignal(1), 0, 0
	tt := show(t, func() {
		OrderTicket(quantity, 100, "USD", func() { bought++ }, func() { sold++ }, OrderTicketOptions{})
	}, 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Increase")
	click(t, tt, "Buy")
	if quantity.Peek() != 2 || bought != 1 || sold != 0 {
		t.Errorf("quantity %d, bought %d, sold %d", quantity.Peek(), bought, sold)
	}
	cues(t, before, sound.Tick, sound.Success)
}

func TestOrderTicketOverflow(t *testing.T) {
	quantity := ui.NewSignal(math.MaxInt)
	tt := show(t, func() {
		OrderTicket(quantity, 100, "USD", func() {}, func() {}, OrderTicketOptions{})
	}, 500, 250)
	settles(t, tt)
	click(t, tt, "Increase")
	if quantity.Peek() != math.MaxInt {
		t.Errorf("quantity overflowed to %d", quantity.Peek())
	}
}

func TestOrderBook(t *testing.T) {
	tt := show(t, func() {
		OrderBook(testLevels(), testAsks(), "USD", OrderBookOptions{})
	}, 500, 300)
	settles(t, tt)
	if !tt.HasText("Bids") || !tt.HasText("USD 99.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestOrderBookFlashLifetime(t *testing.T) {
	rows := list(testLevels()...)
	tt := show(t, func() {
		OrderBook(rows, testAsks(), "USD", OrderBookOptions{})
	}, 500, 300)
	settles(t, tt)
	settles(t, tt)
	r, ok := tt.Find("USD 99.00")
	if !ok {
		t.Fatal("price missing")
	}
	x, y := int(r.X+r.W-2), int(r.Y+r.H/2)
	before := tt.Image().RGBAAt(x, y)
	rows.Set([]BookLevel{{Price: 100, Amount: 8}, {Price: 98, Amount: 4}})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if got := tt.Image().RGBAAt(x, y); got == before {
		t.Errorf("row flash not visible at 100ms: %v", got)
	}
}

func TestDepth(t *testing.T) {
	tt := show(t, func() { Depth(testLevels(), testAsks(), "USD", DepthOptions{}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("Bids") || !tt.HasText("Asks") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPriceAlert(t *testing.T) {
	active := ui.NewSignal(false)
	before := baseline()
	tt := show(t, func() {
		PriceAlert(Above, 100, 120, "USD", active, PriceAlertOptions{})
	}, 500, 180)
	settles(t, tt)
	if !active.Peek() || !tt.HasText("Price alert triggered") {
		t.Errorf("active %v texts %q", active.Peek(), tt.Texts())
	}
	cues(t, before, sound.Notify)
}

func TestConverter(t *testing.T) {
	amount := ui.NewSignal("10")
	tt := show(t, func() {
		Converter(amount, 2, "USD", "EUR", ConverterOptions{})
	}, 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "USD")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("12")
	tt.Frame()
	if !tt.HasText("EUR 24.00") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Tick)
}

func TestConverterOverflow(t *testing.T) {
	amount := ui.NewSignal("1e308")
	tt := show(t, func() {
		Converter(amount, 2, "USD", "EUR", ConverterOptions{})
	}, 500, 220)
	settles(t, tt)
	if !tt.HasText("Enter a number") {
		t.Errorf("overflow texts %q", tt.Texts())
	}
}

func TestInvoice(t *testing.T) {
	lines := []Charge{{ID: "Service", Label: "Service", Amount: 100}}
	tt := show(t, func() {
		Invoice("INV-1", "Due", lines, 10, "USD", InvoiceOptions{})
	}, 500, 300)
	settles(t, tt)
	if !tt.HasText("INV-1") || !tt.HasText("USD 110.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPaymentRequest(t *testing.T) {
	paid := ui.NewSignal(false)
	tt := show(t, func() {
		PaymentRequest(100, "Ana", "USD", paid, PaymentRequestOptions{})
	}, 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Pay")
	if !paid.Peek() {
		t.Error("request was not paid")
	}
	cues(t, before, sound.Success)
}

func TestBills(t *testing.T) {
	paid := list[string]()
	bills := []Bill{{ID: "Electricity", Name: "Electricity", Due: "Friday", Amount: 80}}
	tt := show(t, func() { Bills(bills, paid, "USD", BillsOptions{}) }, 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Pay")
	if len(paid.Peek()) != 1 || !tt.HasText("Paid") {
		t.Errorf("paid %v texts %q", paid.Peek(), tt.Texts())
	}
	cues(t, before, sound.Success)
}

func TestSubscriptions(t *testing.T) {
	rows := []Subscription{{ID: "Music", Name: "Music", Next: "Nov 1", Amount: 10}}
	tt := show(t, func() { Subscriptions(rows, "USD", SubscriptionsOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("Music") || !tt.HasText("Nov 1") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestNetWorth(t *testing.T) {
	points := []NetPoint{{ID: "Jan", Label: "Jan", Assets: 100, Debts: 20}, {ID: "Feb", Label: "Feb", Assets: 150, Debts: 50}}
	tt := show(t, func() { NetWorth(points, "USD", NetWorthOptions{}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("USD 100.00") || !tt.HasText("Net worth") {
		t.Errorf("texts %q", tt.Texts())
	}
}
