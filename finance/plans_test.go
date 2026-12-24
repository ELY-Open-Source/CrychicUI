package finance

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func count(tt *ui.Tester, text string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == text {
			n++
		}
	}
	return n
}

func hover(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	tt.MoveTo(rectOf(t, tt, name).Center())
	tt.Advance(time.Second)
}

func TestPickersKeepIdentityAcrossReorder(t *testing.T) {
	coins := list(Coin{ID: "BTC", Symbol: "BTC", Value: 1}, Coin{ID: "ETH", Symbol: "ETH", Value: 1})
	sent := ui.NewSignal("")
	wt := show(t, func() { Wallet(coins, "USD", sent, WalletOptions{}) }, 500, 400)
	settles(t, wt)
	swapUnderPress(wt, rectOf(t, wt, "Send ETH"), func() { coins.Set([]Coin{coins.Peek()[1], coins.Peek()[0]}) })
	if sent.Peek() != "" {
		t.Errorf("wallet sent the coin that slid under the pointer: %q", sent.Peek())
	}
	payees, sel := list(Payee{ID: "Ana", Name: "Ana"}, Payee{ID: "Kai", Name: "Kai"}), ui.NewSignal("")
	query := ui.NewSignal("")
	pt := show(t, func() { Payees(payees, query, sel, PayeesOptions{}) }, 500, 400)
	settles(t, pt)
	swapUnderPress(pt, rectOf(t, pt, "Kai"), func() { payees.Set([]Payee{payees.Peek()[1], payees.Peek()[0]}) })
	if sel.Peek() != "" {
		t.Errorf("payees chose the row that slid under the pointer: %q", sel.Peek())
	}
	cats, picked := list(categories("Dining", "Travel")...), ui.NewSignal("")
	ct := show(t, func() { Categorize(testTransaction(), cats, picked, "USD", CategorizeOptions{}) }, 500, 300)
	settles(t, ct)
	swapUnderPress(ct, rectOf(t, ct, "Travel"), func() { cats.Set([]Category{cats.Peek()[1], cats.Peek()[0]}) })
	if picked.Peek() != "" {
		t.Errorf("categorize chose the chip that slid under the pointer: %q", picked.Peek())
	}
}

func TestPickersRejectDuplicates(t *testing.T) {
	none := ui.NewSignal("")
	panics(t, `finance: Wallet coin "BTC" needs a unique symbol and amounts of zero or more`, func() {
		Wallet([]Coin{{ID: "a", Symbol: "BTC"}, {ID: "b", Symbol: "BTC"}}, "USD", none, WalletOptions{})
	})
	panics(t, `finance: Payees name "Ana" must be unique and not empty`, func() {
		Payees([]Payee{{ID: "a", Name: "Ana"}, {ID: "b", Name: "Ana"}}, none, none, PayeesOptions{})
	})
	panics(t, `finance: Categorize "Bookstore" category "A1" must be unique and not empty`, func() {
		Categorize(testTransaction(), []Category{{"a", "A1"}, {"b", "A1"}}, none, "USD", CategorizeOptions{})
	})
}

func TestPayeesFilterAndEmpty(t *testing.T) {
	query, sel := ui.NewSignal(""), ui.NewSignal("")
	tt := show(t, func() {
		Payees([]Payee{{ID: "Ana Martínez", Name: "Ana Martínez"}, {ID: "Kai Nakamura", Name: "Kai Nakamura"}}, query, sel, PayeesOptions{})
	}, 500, 400)
	settles(t, tt)
	query.Set("kai")
	tt.Frame()
	settles(t, tt)
	if tt.HasText("Ana Martínez") || !tt.HasText("Kai Nakamura") {
		t.Errorf("filter %q", tt.Texts())
	}
	query.Set("zz")
	tt.Frame()
	settles(t, tt)
	if !tt.HasText("No payees match") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestCategorizeShowsPick(t *testing.T) {
	picked := ui.NewSignal("")
	tt := show(t, func() {
		Categorize(testTransaction(), categories("Dining", "Travel"), picked, "USD", CategorizeOptions{})
	}, 500, 300)
	settles(t, tt)
	if count(tt, "Books") != 1 {
		t.Fatalf("header %q", tt.Texts())
	}
	click(t, tt, "Travel")
	if picked.Peek() != "Travel" || count(tt, "Books") != 0 {
		t.Errorf("pick %q texts %q", picked.Peek(), tt.Texts())
	}
}

func TestAllocationHoverShowsClass(t *testing.T) {
	parts := []AllocationPart{{ID: "Stocks", Name: "Stocks", Share: 0.7}, {ID: "Bonds", Name: "Bonds", Share: 0.3}}
	tt := show(t, func() { Allocation("Mix", parts) }, 500, 400)
	settles(t, tt)
	if count(tt, "Bonds") != 1 || count(tt, "Stocks") != 2 {
		t.Fatalf("center starts on the largest class: %q", tt.Texts())
	}
	hover(t, tt, "Bonds")
	if count(tt, "Bonds") != 2 || count(tt, "30%") != 2 {
		t.Errorf("hover did not reach the center: %q", tt.Texts())
	}
}

func TestCashFlowHoverShowsMonth(t *testing.T) {
	months := []FlowMonth{{ID: "Jun", Label: "Jun", In: 100, Out: 40}, {ID: "Jul", Label: "Jul", In: 300, Out: 90}}
	tt := show(t, func() { CashFlow(months, "USD", CashFlowOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 400.00") || !tt.HasText("Net +USD 270.00") {
		t.Fatalf("totals %q", tt.Texts())
	}
	hover(t, tt, "Jul")
	if !tt.HasText("USD 300.00") || !tt.HasText("USD 90.00") {
		t.Errorf("hovered month %q", tt.Texts())
	}
}

func TestTransferStates(t *testing.T) {
	amount, done := ui.NewSignal(""), ui.NewSignal(false)
	tt := show(t, func() {
		Transfer("Checking", "Savings", amount, "USD", done, TransferOptions{})
	}, 500, 400)
	settles(t, tt)
	if tt.HasText("Enter a positive amount") {
		t.Error("an empty field already shows the error")
	}
	amount.Set("abc")
	tt.Frame()
	settles(t, tt)
	click(t, tt, "Confirm")
	if !tt.HasText("Enter a positive amount") || done.Peek() {
		t.Errorf("invalid amount %q", tt.Texts())
	}
	amount.Set("250")
	tt.Frame()
	settles(t, tt)
	before := baseline()
	click(t, tt, "Confirm")
	settles(t, tt)
	if !done.Peek() || !tt.HasText("USD 250.00 sent to Savings") || !tt.HasText("Sent") {
		t.Errorf("confirmed %v texts %q", done.Peek(), tt.Texts())
	}
	click(t, tt, "Confirm")
	cues(t, before, sound.Send)
}

func TestCardControlsSwitchMoves(t *testing.T) {
	frozen, online, limit := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(2500.0)
	tt := show(t, func() { CardControls(frozen, online, limit, "USD", CardControlsOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 2,500.00") || tt.HasText("Frozen") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Freeze card")
	if !moving(tt) {
		t.Error("the switch does not slide")
	}
	settles(t, tt)
	if !frozen.Peek() || !tt.HasText("Frozen") {
		t.Errorf("frozen %v texts %q", frozen.Peek(), tt.Texts())
	}
}

func TestSavingsGoalStates(t *testing.T) {
	saved := ui.NewSignal(400.0)
	tt := show(t, func() { SavingsGoal("Trip", saved, 1000, "Apr 1", "USD", SavingsGoalOptions{}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("USD 600.00 to go") || !tt.HasText("40%") || tt.HasText("Goal reached") {
		t.Fatalf("texts %q", tt.Texts())
	}
	saved.Set(1000)
	tt.Frame()
	settles(t, tt)
	if !tt.HasText("Goal reached") || !tt.HasText("100%") || tt.HasText("to go") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestReceiptsEmptyAndItems(t *testing.T) {
	receipts := list(Receipt{ID: "Shell", Merchant: "Shell", Date: "Oct 19", Items: 1, Amount: 48.3}, Receipt{ID: "Uber", Merchant: "Uber", Date: "Oct 12", Items: 3, Amount: 23.9})
	tt := show(t, func() { Receipts(receipts, "USD", ReceiptsOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("Oct 19 · 1 item") || !tt.HasText("Oct 12 · 3 items") || !tt.HasText("USD 72.20") {
		t.Fatalf("texts %q", tt.Texts())
	}
	receipts.Set(nil)
	tt.Frame()
	settles(t, tt)
	if !tt.HasText("No receipts scanned") || !tt.HasText("USD 0.00") {
		t.Errorf("empty %q", tt.Texts())
	}
}

func TestTaxSummaryZeroIncome(t *testing.T) {
	tt := show(t, func() { TaxSummary(0, 0, 0.2, "USD", TaxSummaryOptions{}) }, 500, 400)
	settles(t, tt)
	if tt.HasText("effective") || tt.HasText("Take-home") {
		t.Errorf("zero income shows a rate: %q", tt.Texts())
	}
	tt = show(t, func() { TaxSummary(1000, 200, 0.25, "USD", TaxSummaryOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 800.00") || !tt.HasText("USD 200.00") || !tt.HasText("20.0% effective") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestLoanAndMortgageCopy(t *testing.T) {
	tt := show(t, func() { LoanCalc(1000, 0.12, 1, "USD", LoanCalcOptions{}) }, 500, 400)
	settles(t, tt)
	if !tt.HasText("Term") || count(tt, "1 year") != 1 || tt.HasText("1 years") || !tt.HasText("12.00%") || !tt.HasText("USD 66.19") {
		t.Errorf("loan %q", tt.Texts())
	}
	panics(t, "finance: Mortgage needs a positive principal, a rate and 1–50 years", func() { Mortgage(1000, 0.05, 51, "USD", MortgageOptions{}) })
}

func TestPnLSignAndChange(t *testing.T) {
	value := ui.NewSignal(125.0)
	tt := show(t, func() { PnL(value, "USD", PnLOptions{Basis: 5000}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("+") || !tt.HasText("+2.50%") {
		t.Fatalf("gain %q", tt.Texts())
	}
	value.Set(-50)
	tt.Frame()
	settles(t, tt)
	if tt.HasText("+") || !tt.HasText("-1.00%") || !tt.HasText("USD -50.00") {
		t.Errorf("loss %q", tt.Texts())
	}
	panics(t, "finance: PnL change overflows", func() { PnL(math.MaxFloat64, "USD", PnLOptions{Basis: 1e-300}) })
}

func TestExchangeRateInverseAndPair(t *testing.T) {
	points := func(v ...float64) ExchangeRateOptions { return ExchangeRateOptions{Points: always(v)} }
	tt := show(t, func() { ExchangeRate("USD/EUR", 0.8, 0, points(1, 2)) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("1 EUR = 1.2500 USD") || !tt.HasText("+0.00%") {
		t.Errorf("texts %q", tt.Texts())
	}
	for _, pair := range []string{"USDEUR", "USD/", "/EUR"} {
		panics(t, badPair(pair), func() { ExchangeRate(pair, 1, 0, ExchangeRateOptions{}) })
	}
	panics(t, `finance: ExchangeRate "USD/EUR" needs two or more points`, func() { ExchangeRate("USD/EUR", 1, 0, points(1)) })
	panics(t, badPair("USD/EUR"), func() { ExchangeRate("USD/EUR", 1e-310, 0, ExchangeRateOptions{}) })
}

func TestCreditScoreBands(t *testing.T) {
	for score, band := range map[int]string{300: "Poor", 549: "Poor", 550: "Fair", 649: "Fair", 650: "Good", 749: "Good", 750: "Excellent", 850: "Excellent"} {
		tt := show(t, func() { CreditScore(score, CreditScoreOptions{}) }, 500, 400)
		tt.Frame()
		if !tt.HasText(band) {
			t.Errorf("%d: %q", score, tt.Texts())
		}
	}
}

func TestMarketStatusCountdown(t *testing.T) {
	tt := show(t, func() {
		next := ui.Current().Now().Add(2*time.Hour + 14*time.Minute)
		MarketStatus(always(true), always(next), MarketStatusOptions{})
	}, 500, 300)
	tt.Frame()
	if !tt.HasText("02:14:00") || !tt.HasText("Closes in") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(61500 * time.Millisecond)
	if !tt.HasText("02:12:59") {
		t.Errorf("after a minute %q", tt.Texts())
	}
}

func TestRiskMeterNames(t *testing.T) {
	tt := show(t, func() { RiskMeter(5, RiskMeterOptions{}) }, 500, 300)
	settles(t, tt)
	if !tt.HasText("Very high") || !tt.HasText("5 of 5") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSplitBillOverflowFaces(t *testing.T) {
	people := ui.NewSignal(6)
	tt := show(t, func() { SplitBill(70, people, "USD", SplitBillOptions{}) }, 500, 300)
	settles(t, tt)
	if tt.HasText("+1") {
		t.Fatalf("six people need no overflow: %q", tt.Texts())
	}
	click(t, tt, "Increase")
	settles(t, tt)
	if !tt.HasText("+1") || !tt.HasText("USD 10.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestStatementTotals(t *testing.T) {
	rows := []Transaction{{ID: "Payroll", Merchant: "Payroll", Category: "Salary", Amount: 100}, {ID: "Rent", Merchant: "Rent", Category: "Home", Amount: -40},
		{ID: "Cafe", Merchant: "Cafe", Category: "Dining", Amount: -5}}
	tt := show(t, func() { Statement("May", rows, "USD", StatementOptions{}) }, 500, 600)
	settles(t, tt)
	for _, want := range []string{"USD 100.00", "USD 45.00", "USD 55.00", "Money in", "Money out"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, strings.Join(tt.Texts(), " | "))
		}
	}
}
