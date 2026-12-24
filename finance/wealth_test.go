package finance

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestAllocation(t *testing.T) {
	parts := []AllocationPart{{ID: "Stocks", Name: "Stocks", Share: 0.6}, {ID: "Cash", Name: "Cash", Share: 0.4}}
	tt := show(t, func() { Allocation("Allocation", parts) }, 500, 250)
	settles(t, tt)
	if !tt.HasText("Stocks") || !tt.HasText("60%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWallet(t *testing.T) {
	sent := ui.NewSignal("")
	coins := []Coin{{ID: "BTC", Symbol: "BTC", Amount: 0.5, Value: 20000}}
	tt := show(t, func() { Wallet(coins, "USD", sent, WalletOptions{}) }, 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Send BTC")
	if sent.Peek() != "BTC" {
		t.Errorf("sent %q", sent.Peek())
	}
	cues(t, before, sound.Send)
}

func TestLoanCalc(t *testing.T) {
	tt := show(t, func() { LoanCalc(1000, 0.12, 1, "USD", LoanCalcOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("USD 88.85") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestLoanCalcTinyRate(t *testing.T) {
	tt := show(t, func() { LoanCalc(1000, 1e-16, 1, "USD", LoanCalcOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("Monthly payment") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMortgage(t *testing.T) {
	tt := show(t, func() { Mortgage(1000, 0.12, 2, "USD", MortgageOptions{}) }, 500, 250)
	settles(t, tt)
	if !tt.HasText("USD 1,000.00") || !tt.HasText("Year 2") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTaxSummary(t *testing.T) {
	tt := show(t, func() { TaxSummary(1000, 100, 0.1, "USD", TaxSummaryOptions{}) }, 500, 220)
	settles(t, tt)
	if !tt.HasText("USD 90.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSplitBill(t *testing.T) {
	people := ui.NewSignal(2)
	tt := show(t, func() { SplitBill(100, people, "USD", SplitBillOptions{}) }, 500, 220)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Increase")
	if people.Peek() != 3 || !tt.HasText("USD 33.33") {
		t.Errorf("people %d texts %q", people.Peek(), tt.Texts())
	}
	cues(t, before, sound.Tick)
}

func TestSplitBillBounds(t *testing.T) {
	people := ui.NewSignal(101)
	panics(t, "finance: SplitBill has invalid data", func() { SplitBill(100, people, "USD", SplitBillOptions{}) })
}

func TestSplitBillCopy(t *testing.T) {
	people := ui.NewSignal(2)
	tt := show(t, func() {
		SplitBill(100, people, "USD", SplitBillOptions{Decrease: "Fewer", Increase: "More"})
	}, 500, 220)
	if !tt.HasText("Fewer") || !tt.HasText("More") {
		t.Errorf("custom labels %q", tt.Texts())
	}
}

func TestSavingsGoal(t *testing.T) {
	tt := show(t, func() {
		SavingsGoal("Home", 500, 1000, "2027-01-01", "USD", SavingsGoalOptions{})
	}, 500, 220)
	settles(t, tt)
	if !tt.HasText("Target 2027-01-01") || !tt.HasText("USD 500.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTransfer(t *testing.T) {
	amount, confirmed := ui.NewSignal("100"), ui.NewSignal(false)
	tt := show(t, func() {
		Transfer("Checking", "Savings", amount, "USD", confirmed, TransferOptions{})
	}, 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Confirm")
	if !confirmed.Peek() {
		t.Error("transfer was not confirmed")
	}
	cues(t, before, sound.Send)
}

func TestCardControls(t *testing.T) {
	frozen, online, limit := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(1000.0)
	tt := show(t, func() {
		CardControls(frozen, online, limit, "USD", CardControlsOptions{})
	}, 500, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Freeze card")
	click(t, tt, "Online payments")
	if !frozen.Peek() || online.Peek() {
		t.Errorf("frozen %v online %v", frozen.Peek(), online.Peek())
	}
	cues(t, before, sound.Toggle, sound.Toggle)
}

func TestStatement(t *testing.T) {
	tt := show(t, func() {
		Statement("October", []Transaction{testTransaction()}, "USD", StatementOptions{})
	}, 500, 220)
	settles(t, tt)
	if !tt.HasText("October") || !tt.HasText("USD -24.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}
