package finance

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// pixels copies what the window shows in r.
func pixels(tt *ui.Tester, r ui.Rect) []byte {
	img := tt.Image()
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		from := img.PixOffset(int(r.X), y)
		out = append(out, img.Pix[from:from+4*int(r.W)]...)
	}
	return out
}

func TestCardsFollowTheirValues(t *testing.T) {
	list, text := func() {}, ui.NewSignal("10")
	no, none, one := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(1)
	bids, asks := testLevels(), testAsks()
	for name, tc := range map[string]struct {
		view func(v func() float64)
		want string
	}{
		"Allocation": {func(v func() float64) {
			Allocation("Mix", func() []AllocationPart { return []AllocationPart{{"a", "A", v() / 10}, {"b", "B", 0.2}} })
		}, "75%"},
		"Balance": {func(v func() float64) { Balance(v, "USD", no, BalanceOptions{}) }, "USD 6.00"},
		"Bills": {func(v func() float64) {
			Bills(func() []Bill { return []Bill{{ID: "a", Name: "A", Due: "May", Amount: v()}} }, ui.NewSignalFunc([]string(nil), nil), "USD", BillsOptions{})
		}, "USD 6.00"},
		"Budget": {func(v func() float64) {
			Budget(func() []BudgetItem { return []BudgetItem{{"a", "A", v(), 10}} }, "USD", BudgetOptions{})
		}, "USD 4.00 left"},
		"CashFlow": {func(v func() float64) {
			CashFlow(func() []FlowMonth { return []FlowMonth{{"a", "A", v(), 1}} }, "USD", CashFlowOptions{})
		}, "Net +USD 5.00"},
		"Converter": {func(v func() float64) { Converter(text, v, "USD", "EUR", ConverterOptions{}) }, "EUR 60.00"},
		"CreditScore": {func(v func() float64) {
			CreditScore(func() int { return 100 * int(v()) }, CreditScoreOptions{})
		}, "600"},
		"Depth": {func(v func() float64) {
			Depth(func() []BookLevel { return []BookLevel{{99, v()}, {96, 1}} }, asks, "USD", DepthOptions{})
		}, ""},
		"Dividends": {func(v func() float64) {
			Dividends(func() []Dividend { return []Dividend{{ID: "a", Symbol: "A", Date: "May", Amount: v()}} }, "USD", DividendsOptions{})
		}, "USD 6.00"},
		"ExchangeRate": {func(v func() float64) {
			ExchangeRate("USD/EUR", v, v, ExchangeRateOptions{Points: func() []float64 { return []float64{1, v(), 5} }})
		}, "6.0000"},
		"Holdings": {func(v func() float64) {
			Holdings(func() []Holding { return []Holding{{ID: "a", Symbol: "A", Shares: v(), Price: 2}} }, "USD", HoldingsOptions{})
		}, "6 shares"},
		"Invoice": {func(v func() float64) {
			Invoice("1", "Due", func() []Charge { return []Charge{{"a", "A", v()}} }, v, "USD", InvoiceOptions{})
		}, "USD 12.00"},
		"LoanCalc": {func(v func() float64) { LoanCalc(1200, 0.1, func() int { return int(v()) }, "USD", LoanCalcOptions{}) }, "6 years"},
		"Mortgage": {func(v func() float64) { Mortgage(1200, 0.1, func() int { return int(v()) }, "USD", MortgageOptions{}) }, "Year 6"},
		"NetWorth": {func(v func() float64) {
			NetWorth(func() []NetPoint { return []NetPoint{{"a", "A", 1, 0}, {"b", "B", 9, 0}, {"c", "C", v(), 0}} }, "USD", NetWorthOptions{})
		}, "+500.00%"},
		"OrderBook": {func(v func() float64) {
			OrderBook(bids, func() []BookLevel { return []BookLevel{{100 + v(), 1}} }, "USD", OrderBookOptions{})
		}, "Spread USD 7.00"},
		"OrderTicket":    {func(v func() float64) { OrderTicket(one, v, "USD", list, list, OrderTicketOptions{}) }, "USD 6.00"},
		"PaymentRequest": {func(v func() float64) { PaymentRequest(v, "Ana", "USD", no, PaymentRequestOptions{}) }, "USD 6.00"},
		"PnL":            {func(v func() float64) { PnL(v, "USD", PnLOptions{Basis: 100}) }, "+6.00%"},
		"PriceAlert":     {func(v func() float64) { PriceAlert(Above, 10, v, "USD", no, PriceAlertOptions{}) }, "Now USD 6.00"},
		"Receipts": {func(v func() float64) {
			Receipts(func() []Receipt { return []Receipt{{"a", "A", "May", int(v()), 1}} }, "USD", ReceiptsOptions{})
		}, "May · 6 items"},
		"RiskMeter":   {func(v func() float64) { RiskMeter(func() int { return int(v()) - 2 }, RiskMeterOptions{}) }, "4 of 5"},
		"SavingsGoal": {func(v func() float64) { SavingsGoal("Trip", v, 10, "May", "USD", SavingsGoalOptions{}) }, "60%"},
		"Spending": {func(v func() float64) {
			Spending(func() []Spend { return []Spend{{"a", "A", v()}, {"b", "B", 6}} }, "USD", SpendingOptions{})
		}, "USD 12.00"},
		"SplitBill": {func(v func() float64) { SplitBill(v, one, "USD", SplitBillOptions{}) }, "USD 6.00"},
		"Statement": {func(v func() float64) {
			Statement("May", func() []Transaction {
				return []Transaction{{ID: "a", Merchant: "A", Category: "B", Amount: v()}}
			}, "USD", StatementOptions{})
		}, "USD 6.00"},
		"Subscriptions": {func(v func() float64) {
			Subscriptions(func() []Subscription { return []Subscription{{ID: "a", Name: "A", Next: "May", Amount: v()}} }, "USD", SubscriptionsOptions{})
		}, "USD 6.00"},
		"TaxSummary": {func(v func() float64) { TaxSummary(v, 1, 0.5, "USD", TaxSummaryOptions{}) }, "USD 2.50"},
		"Ticker":     {func(v func() float64) { Ticker("A", v, v, "USD", TickerOptions{}) }, "+6.00%"},
		"Transactions": {func(v func() float64) {
			Transactions(func() []Transaction {
				return []Transaction{{ID: "a", Merchant: "A", Category: "B", Amount: v()}}
			}, "USD", TransactionsOptions{})
		}, "USD 6.00"},
		"Wallet": {func(v func() float64) {
			Wallet(func() []Coin { return []Coin{{ID: "a", Symbol: "A", Amount: v()}} }, "USD", none, WalletOptions{})
		}, "6 A"},
		"Watchlist": {func(v func() float64) {
			Watchlist(func() []WatchItem {
				return []WatchItem{{ID: "a", Symbol: "A", Price: v(), Points: []float64{1, v(), 5}}}
			}, "USD", none, WatchlistOptions{})
		}, "USD 6.00"},
	} {
		t.Run(name, func(t *testing.T) {
			v := ui.NewSignal(3.0)
			tt := show(t, func() { tc.view(v.Get) }, 500, 700)
			settles(t, tt)
			if tc.want != "" && tt.HasExactText(tc.want) {
				t.Fatalf("%q shows too early: %q", tc.want, tt.Texts())
			}
			plots, before := []ui.AccessInfo{}, [][]byte{}
			for _, a := range tt.AccessAll() {
				if (a.Role == ui.RoleImage || a.Role == ui.RoleMeter) && a.Bounds.H > 0 {
					plots, before = append(plots, a), append(before, pixels(tt, a.Bounds))
				}
			}
			v.Set(6)
			settles(t, tt)
			if tc.want != "" && !tt.HasExactText(tc.want) {
				t.Errorf("no %q in %q", tc.want, tt.Texts())
			}
			for i, a := range plots {
				if bytes.Equal(before[i], pixels(tt, a.Bounds)) {
					t.Errorf("the plot %q looks as before", a.Name)
				}
			}
		})
	}
}

func TestTapeFollowsItsItems(t *testing.T) {
	price := ui.NewSignal(3.0)
	tt := show(t, func() {
		TickerTape(func() []TickerItem { return []TickerItem{{"a", "A", price.Get(), 1}} }, "USD")
	}, 500, 100)
	price.Set(6)
	tt.Frame()
	if !tt.HasExactText("USD 6.00") || tt.HasExactText("USD 3.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMarketStatusFollowsBoth(t *testing.T) {
	open, next := ui.NewSignal(true), ui.NewSignal(time.Unix(1_000_000, 0).Add(time.Minute))
	tt := show(t, func() { MarketStatus(open.Get, next.Get, MarketStatusOptions{}) }, 500, 200)
	open.Set(false)
	next.Set(tt.Now().Add(time.Hour))
	tt.Frame()
	if !tt.HasExactText("Market closed") || !tt.HasExactText("Opens in") || !tt.HasExactText("01:00:00") {
		t.Errorf("texts %q", tt.Texts())
	}
	next.Set(tt.Now().Add(1500 * time.Millisecond))
	tt.Advance(2 * time.Second)
	if tt.HasText("Opens in") {
		t.Errorf("a past time still counts: %q", tt.Texts())
	}
	if d, on := tt.NextTimer(); on {
		t.Errorf("a timer runs on, due in %v", d)
	}
}

func TestOnChangeIsForTheUser(t *testing.T) {
	yes, name, people := ui.NewSignal(false), ui.NewSignal(""), ui.NewSignal(2)
	paid, online, limit := ui.NewSignalFunc([]string(nil), nil), ui.NewSignal(true), ui.NewSignal(100.0)
	text, query := ui.NewSignal("10"), ui.NewSignal("")
	for card, tc := range map[string]struct {
		view  func() ui.Element
		set   func()
		press string
	}{
		"Balance": {func() ui.Element { return Balance(1, "USD", yes, BalanceOptions{}) }, func() { yes.Set(true); yes.Set(false) }, "Hide balance"},
		"Bills": {func() ui.Element {
			return Bills([]Bill{{ID: "a", Name: "A", Due: "May", Amount: 1}, {ID: "b", Name: "B", Due: "May", Amount: 1}}, paid, "USD", BillsOptions{})
		}, func() { paid.Set([]string{"a"}) }, "Pay B"},
		"CardControls": {func() ui.Element { return CardControls(yes, online, limit, "USD", CardControlsOptions{}) }, func() { limit.Set(200); online.Set(false) }, "Freeze card"},
		"Categorize": {func() ui.Element {
			return Categorize(testTransaction(), categories("A1", "B1"), name, "USD", CategorizeOptions{})
		}, func() { name.Set("A1") }, "B1"},
		"Payees": {func() ui.Element {
			return Payees([]Payee{{ID: "A1", Name: "Ana"}, {ID: "B1", Name: "Kai"}}, query, name, PayeesOptions{})
		}, func() { name.Set("A1"); query.Set("k") }, "Kai"},
		"PaymentRequest": {func() ui.Element { return PaymentRequest(1, "Ana", "USD", yes, PaymentRequestOptions{}) }, func() { yes.Set(true); yes.Set(false) }, "Pay"},
		"SplitBill":      {func() ui.Element { return SplitBill(1, people, "USD", SplitBillOptions{}) }, func() { people.Set(3) }, "Increase"},
		"Transfer":       {func() ui.Element { return Transfer("A", "B", text, "USD", yes, TransferOptions{}) }, func() { text.Set("20") }, "Confirm"},
		"Wallet": {func() ui.Element {
			return Wallet([]Coin{{ID: "A1", Symbol: "A"}, {ID: "B1", Symbol: "B"}}, "USD", name, WalletOptions{})
		}, func() { name.Set("A1") }, "Send B"},
		"Watchlist": {func() ui.Element {
			points := []float64{1, 2}
			return Watchlist([]WatchItem{{ID: "A1", Symbol: "A", Points: points}, {ID: "B1", Symbol: "B", Points: points}}, "USD", name, WatchlistOptions{})
		}, func() { name.Set("A1") }, "B"},
	} {
		t.Run(card, func(t *testing.T) {
			yes.Set(false)
			name.Set("")
			query.Set("")
			n := 0
			tt := show(t, func() { tc.view().OnChange(func() { n++ }) }, 500, 500)
			settles(t, tt)
			tc.set()
			settles(t, tt)
			if n != 0 {
				t.Errorf("the app's own Set calls OnChange %d times", n)
			}
			click(t, tt, tc.press)
			settles(t, tt)
			if n != 1 {
				t.Errorf("a press calls OnChange %d times", n)
			}
		})
	}
}
