package gallery

import (
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/finance"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var financeEntries2 = []Entry{
	{ID: 1036, Name: "Allocation", Category: "finance", Summary: "Shares by asset class as a donut.", Demo: demoAllocation},
	{ID: 1037, Name: "Wallet", Category: "finance", Summary: "Coins with balances and send; cue Send.", Demo: demoWallet},
	{ID: 1038, Name: "LoanCalc", Category: "finance", Summary: "Payment from amount, rate, term; rolls.", Demo: demoLoanCalc},
	{ID: 1039, Name: "Mortgage", Category: "finance", Summary: "Principal and interest over years.", Demo: demoMortgage},
	{ID: 1040, Name: "TaxSummary", Category: "finance", Summary: "Income, deductions, tax due.", Demo: demoTaxSummary},
	{ID: 1041, Name: "SplitBill", Category: "finance", Summary: "Total split among people; cue Tick.", Demo: demoSplitBill},
	{ID: 1042, Name: "SavingsGoal", Category: "finance", Summary: "Goal with saved bar and target date.", Demo: demoSavingsGoal},
	{ID: 1043, Name: "Transfer", Category: "finance", Summary: "From, to, amount, confirm; cue Send.", Demo: demoFinanceTransfer},
	{ID: 1044, Name: "CardControls", Category: "finance", Summary: "Freeze, limits, online toggles; cue Toggle.", Demo: demoCardControls},
	{ID: 1045, Name: "Statement", Category: "finance", Summary: "Month statement rows and totals.", Demo: demoStatement},
	{ID: 1046, Name: "CashFlow", Category: "finance", Summary: "In and out bars by month.", Demo: demoCashFlow},
	{ID: 1047, Name: "Dividends", Category: "finance", Summary: "Payments by date.", Demo: demoDividends},
	{ID: 1048, Name: "RiskMeter", Category: "finance", Summary: "Risk 1–5 on a scale.", Demo: demoRiskMeter},
	{ID: 1049, Name: "ExchangeRate", Category: "finance", Summary: "Pair with rate and change.", Demo: demoExchangeRate},
	{ID: 1050, Name: "Payees", Category: "finance", Summary: "Saved payees with search; cue Select.", Demo: demoPayees},
	{ID: 1051, Name: "Categorize", Category: "finance", Summary: "Category chips for a transaction; cue Select.", Demo: demoCategorize},
	{ID: 1052, Name: "Receipts", Category: "finance", Summary: "Scanned receipt list with totals.", Demo: demoFinanceReceipts},
	{ID: 1053, Name: "CreditScore", Category: "finance", Summary: "Score on an arc with band.", Demo: demoCreditScore},
	{ID: 1054, Name: "MarketStatus", Category: "finance", Summary: "Open or closed with time to next.", Demo: demoMarketStatus},
	{ID: 1055, Name: "PnL", Category: "finance", Summary: "Profit and loss with sign color; rolls.", Demo: demoPnL},
}

func init() { register(financeEntries2...) }

func demoAllocation(log func(string)) {
	parts := []finance.AllocationPart{{ID: "US stocks", Name: "US stocks", Share: 0.45}, {ID: "International", Name: "International", Share: 0.2},
		{ID: "Bonds", Name: "Bonds", Share: 0.2}, {ID: "Real estate", Name: "Real estate", Share: 0.1}, {ID: "Cash", Name: "Cash", Share: 0.05}}
	ui.Column().Style(s.Width(440)).Children(func() { finance.Allocation("Portfolio mix", parts) })
}

func demoWallet(log func(string)) {
	sent := ui.NewSignal("")
	coins := []finance.Coin{{ID: "BTC", Symbol: "BTC", Name: "Bitcoin", Amount: 0.1842, Value: 12480.55},
		{ID: "ETH", Symbol: "ETH", Name: "Ethereum", Amount: 2.35, Value: 6122.40}, {ID: "SOL", Symbol: "SOL", Name: "Solana", Amount: 18.4, Value: 2719.52},
		{ID: "USDC", Symbol: "USDC", Name: "USD Coin", Amount: 850, Value: 850}}
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Wallet(coins, "USD", sent, finance.WalletOptions{}).OnChange(func() { log("sent " + sent.Peek()) })
	})
}

func demoLoanCalc(log func(string)) {
	amount := ui.NewSignal(24000.0)
	ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
		finance.LoanCalc(amount, 0.069, 5, "USD", finance.LoanCalcOptions{Title: "Car loan"})
		ui.Slider(amount, 5000, 60000).Label("Loan amount").Style(s.Width(s.Fill)).
			OnChange(func() { log(fmt.Sprintf("amount %.0f", amount.Peek())) })
	})
}

func demoMortgage(log func(string)) {
	ui.Column().Style(s.Width(460)).Children(func() {
		finance.Mortgage(420000, 0.0625, 30, "USD", finance.MortgageOptions{})
	})
}

func demoTaxSummary(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		finance.TaxSummary(96500, 14600, 0.22, "USD", finance.TaxSummaryOptions{Title: "2026 federal estimate"})
	})
}

func demoSplitBill(log func(string)) {
	people := ui.NewSignal(4)
	ui.Column().Style(s.Width(380)).Children(func() {
		finance.SplitBill(186.40, people, "USD", finance.SplitBillOptions{Title: "Dinner at Nopa"}).
			OnChange(func() { log(fmt.Sprintf("people %d", people.Peek())) })
	})
}

func demoSavingsGoal(log func(string)) {
	ui.Column().Style(s.Width(380), s.Gap(12)).Children(func() {
		finance.SavingsGoal("Kyoto trip", 2840, 4500, "Apr 1, 2027", "USD", finance.SavingsGoalOptions{Icon: "plane"})
		finance.SavingsGoal("Emergency fund", 12000, 12000, "Dec 31, 2026", "USD", finance.SavingsGoalOptions{Icon: "shield"})
	})
}

func demoFinanceTransfer(log func(string)) {
	amount, confirmed := ui.NewSignal("250.00"), ui.NewSignal(false)
	ui.Column().Style(s.Width(420), s.Gap(12)).Children(func() {
		finance.Transfer("Everyday checking", "High-yield savings", amount, "USD", confirmed, finance.TransferOptions{}).OnChange(func() {
			if confirmed.Peek() {
				log("confirmed")
			} else {
				log(fmt.Sprintf("amount %d runes", utf8.RuneCountInString(amount.Peek())))
			}
		})
		ui.Show(confirmed, func() {
			ui.Button("New transfer").OnClick(func() {
				confirmed.Set(false)
				log("reset")
			})
		})
	})
}

func demoCardControls(log func(string)) {
	frozen, online, limit := ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(2500.0)
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.CardControls(frozen, online, limit, "USD", finance.CardControlsOptions{Title: "Visa ending 4242"}).OnChange(func() {
			log(fmt.Sprintf("frozen %v online %v limit %.0f", frozen.Peek(), online.Peek(), limit.Peek()))
		})
	})
}

func demoStatement(log func(string)) {
	rows := []finance.Transaction{
		{ID: "Acme Corp payroll", Merchant: "Acme Corp payroll", Category: "Salary", Amount: 4200, When: "Oct 1"},
		{ID: "Bayview Apartments", Merchant: "Bayview Apartments", Category: "Rent", Amount: -2100, When: "Oct 1", Icon: "house"},
		demoFinanceTransaction(),
		{ID: "PG&E", Merchant: "PG&E", Category: "Utilities", Amount: -86.40, When: "Oct 14", Icon: "zap"},
	}
	ui.Column().Style(s.Width(440)).Children(func() {
		finance.Statement("October 2026", rows, "USD", finance.StatementOptions{})
	})
}

func demoCashFlow(log func(string)) {
	months := []finance.FlowMonth{{ID: "May", Label: "May", In: 5200, Out: 3900}, {ID: "Jun", Label: "Jun", In: 5200, Out: 4650},
		{ID: "Jul", Label: "Jul", In: 6100, Out: 4200}, {ID: "Aug", Label: "Aug", In: 5200, Out: 5480}, {ID: "Sep", Label: "Sep", In: 5400, Out: 3720},
		{ID: "Oct", Label: "Oct", In: 5900, Out: 4110}}
	ui.Column().Style(s.Width(460)).Children(func() { finance.CashFlow(months, "USD", finance.CashFlowOptions{}) })
}

func demoDividends(log func(string)) {
	payments := []finance.Dividend{{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Date: "Nov 14", Amount: 31.25},
		{ID: "MSFT", Symbol: "MSFT", Name: "Microsoft", Date: "Dec 11", Amount: 46.48}, {ID: "KO", Symbol: "KO", Name: "Coca-Cola", Date: "Dec 15", Amount: 61.20},
		{ID: "VTI", Symbol: "VTI", Name: "Vanguard Total Market", Date: "Dec 26", Amount: 118.90}}
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Dividends(payments, "USD", finance.DividendsOptions{Title: "Upcoming dividends"})
	})
}

func demoRiskMeter(log func(string)) {
	level := ui.NewSignal(3)
	ui.Column().Style(s.Width(400), s.Gap(12)).Children(func() {
		finance.RiskMeter(level, finance.RiskMeterOptions{Title: "Growth portfolio"})
		ui.Button("Raise risk").OnClick(func() {
			level.Set(level.Peek()%5 + 1)
			log(fmt.Sprintf("level %d", level.Peek()))
		})
	})
}

func demoExchangeRate(log func(string)) {
	trend := func(points ...float64) finance.ExchangeRateOptions {
		return finance.ExchangeRateOptions{Points: func() []float64 { return points }}
	}
	ui.Column().Style(s.Width(400), s.Gap(12)).Children(func() {
		finance.ExchangeRate("USD/EUR", 0.9214, -1.05, trend(0.9312, 0.9288, 0.9301, 0.9254, 0.9230, 0.9246, 0.9198, 0.9214))
		finance.ExchangeRate("GBP/USD", 1.2768, 0.42, trend(1.262, 1.265, 1.268, 1.266, 1.2768))
	})
}

func demoPayees(log func(string)) {
	query, selected := ui.NewSignal(""), ui.NewSignal("")
	payees := []finance.Payee{{ID: "Ana Martínez", Name: "Ana Martínez", Detail: "Chase •••• 4821"}, {ID: "Kai Nakamura", Name: "Kai Nakamura", Detail: "Wells Fargo •••• 0937"},
		{ID: "Bayview Apartments", Name: "Bayview Apartments", Detail: "Rent · Bank of America •••• 5512"}, {ID: "Priya Shah", Name: "Priya Shah", Detail: "Venmo @priya-s"},
		{ID: "Golden Gate Dental", Name: "Golden Gate Dental", Detail: "Billing •••• 2290"}}
	ui.Column().Style(s.Width(400)).Children(func() {
		finance.Payees(payees, query, selected, finance.PayeesOptions{}).OnChange(func() {
			log(fmt.Sprintf("selected %q query %d", selected.Peek(), utf8.RuneCountInString(query.Peek())))
		})
	})
}

func demoCategorize(log func(string)) {
	selected := ui.NewSignal("Groceries")
	categories := []finance.Category{{ID: "Groceries", Name: "Groceries"}, {ID: "Dining", Name: "Dining"},
		{ID: "Household", Name: "Household"}, {ID: "Health", Name: "Health"}, {ID: "Gifts", Name: "Gifts"}}
	icons := []string{"shopping-cart", "utensils", "house", "heart-pulse", "gift"}
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Categorize(demoFinanceTransaction(), categories, selected, "USD", finance.CategorizeOptions{Icons: icons}).
			OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoFinanceReceipts(log func(string)) {
	receipts := []finance.Receipt{{ID: "Trader Joe's", Merchant: "Trader Joe's", Date: "Oct 21", Items: 14, Amount: 67.18},
		{ID: "Shell", Merchant: "Shell", Date: "Oct 19", Items: 1, Amount: 48.30}, {ID: "Office Depot", Merchant: "Office Depot", Date: "Oct 16", Items: 6, Amount: 112.45},
		{ID: "Uber", Merchant: "Uber", Date: "Oct 12", Items: 1, Amount: 23.90}}
	ui.Column().Style(s.Width(420)).Children(func() { finance.Receipts(receipts, "USD", finance.ReceiptsOptions{}) })
}

func demoCreditScore(log func(string)) {
	ui.Column().Style(s.Width(400)).Children(func() {
		finance.CreditScore(742, finance.CreditScoreOptions{Note: "Updated Oct 20 · Experian"})
	})
}

func demoMarketStatus(log func(string)) {
	start := ui.Current().Now()
	market := func(open bool, left time.Duration, o finance.MarketStatusOptions) {
		finance.MarketStatus(func() bool { return open }, func() time.Time { return start.Add(left) }, o)
	}
	ui.Column().Style(s.Width(400), s.Gap(12)).Children(func() {
		market(true, 2*time.Hour+14*time.Minute, finance.MarketStatusOptions{Open: "NYSE open"})
		market(false, 17*time.Hour+44*time.Minute, finance.MarketStatusOptions{Closed: "LSE closed"})
	})
}

func demoPnL(log func(string)) {
	day, values := ui.NewSignal(0), []float64{1284.60, -412.35, 96.10}
	ui.Column().Style(s.Width(380), s.Gap(12)).Children(func() {
		finance.PnL(func() float64 { return values[day.Get()] }, "USD", finance.PnLOptions{Period: "Today", Basis: 48250})
		ui.Button("Next day").OnClick(func() {
			day.Set((day.Peek() + 1) % len(values))
			log(fmt.Sprintf("pnl %.2f", values[day.Peek()]))
		})
	})
}
