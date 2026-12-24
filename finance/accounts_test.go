package finance

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCashFlow(t *testing.T) {
	months := []FlowMonth{{ID: "Jan", Label: "Jan", In: 100, Out: 40}}
	tt := show(t, func() { CashFlow(months, "USD", CashFlowOptions{}) }, 500, 220)
	settles(t, tt)
	if !tt.HasText("Jan") || !tt.HasText("USD 100.00") || !tt.HasText("USD 40.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDividends(t *testing.T) {
	payments := []Dividend{{ID: "MYGO", Symbol: "MYGO", Date: "Nov 1", Amount: 5}}
	tt := show(t, func() { Dividends(payments, "USD", DividendsOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("MYGO") || !tt.HasText("Nov 1") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRiskMeter(t *testing.T) {
	tt := show(t, func() { RiskMeter(4, RiskMeterOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("Low risk") || !tt.HasText("High risk") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRiskMeterMotion(t *testing.T) {
	level := ui.NewSignal(1)
	tt := show(t, func() { RiskMeter(level, RiskMeterOptions{}) }, 500, 180)
	settles(t, tt)
	level.Set(4)
	tt.Frame()
	if !moving(tt) {
		t.Error("risk colors do not animate")
	}
}

func TestExchangeRate(t *testing.T) {
	tt := show(t, func() { ExchangeRate("USD/EUR", 0.85, 1.2, ExchangeRateOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("USD/EUR") || !tt.HasText("0.8500") || !tt.HasText("+1.20%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestPayees(t *testing.T) {
	query, selected := ui.NewSignal(""), ui.NewSignal("")
	tt := show(t, func() {
		Payees([]Payee{{ID: "Ana", Name: "Ana"}, {ID: "Kai", Name: "Kai"}}, query, selected, PayeesOptions{})
	}, 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Kai")
	if selected.Peek() != "Kai" {
		t.Errorf("selected %q", selected.Peek())
	}
	cues(t, before, sound.Select)
}

func TestCategorize(t *testing.T) {
	selected := ui.NewSignal("")
	tt := show(t, func() {
		Categorize(testTransaction(), categories("Books", "Food"), selected, "USD", CategorizeOptions{})
	}, 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Food")
	if selected.Peek() != "Food" || !tt.HasText("Food") {
		t.Errorf("selected %q texts %q", selected.Peek(), tt.Texts())
	}
	cues(t, before, sound.Select)
}

func TestReceipts(t *testing.T) {
	receipts := []Receipt{{ID: "Bookstore", Merchant: "Bookstore", Date: "Oct 1", Amount: 24}}
	tt := show(t, func() { Receipts(receipts, "USD", ReceiptsOptions{}) }, 500, 220)
	settles(t, tt)
	if !tt.HasText("Bookstore") || !tt.HasText("USD 24.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCreditScore(t *testing.T) {
	tt := show(t, func() { CreditScore(800, CreditScoreOptions{}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("800") || !tt.HasText("Excellent") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMarketStatus(t *testing.T) {
	next := time.Now().Add(time.Hour)
	tt := show(t, func() { MarketStatus(always(true), always(next), MarketStatusOptions{}) }, 500, 180)
	tt.Frame()
	if !tt.HasText("Market open") || !tt.HasText("Next") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMarketStatusCopy(t *testing.T) {
	next := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	tt := show(t, func() {
		MarketStatus(always(false), always(next), MarketStatusOptions{DateFormat: "2006-01-02"})
	}, 500, 180)
	if !tt.HasText("Next 2026-12-01") {
		t.Errorf("custom date format %q", tt.Texts())
	}
}

func TestPnL(t *testing.T) {
	tt := show(t, func() { PnL(-25, "USD", PnLOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("USD -25.00") || !tt.HasText("Profit and loss") {
		t.Errorf("texts %q", tt.Texts())
	}
}
