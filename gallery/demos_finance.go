package gallery

import (
	"fmt"
	"unicode/utf8"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/finance"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var financeEntries = []Entry{
	{ID: 1016, Name: "Balance", Category: "finance", Summary: "Balance with a hide toggle; digits roll; cue Toggle.", Demo: demoBalance},
	{ID: 1017, Name: "AccountCard", Category: "finance", Summary: "Bank card face with masked number.", Demo: demoAccountCard},
	{ID: 1018, Name: "Transactions", Category: "finance", Summary: "Rows with merchant, category, amount sign.", Demo: demoTransactions},
	{ID: 1019, Name: "TransactionRow", Category: "finance", Summary: "One row with icon and amount; fades in.", Demo: demoTransactionRow},
	{ID: 1020, Name: "Spending", Category: "finance", Summary: "Categories with bars of spend.", Demo: demoSpending},
	{ID: 1021, Name: "Budget", Category: "finance", Summary: "Category budgets with used bars.", Demo: demoBudget},
	{ID: 1022, Name: "Holdings", Category: "finance", Summary: "Positions with value and change.", Demo: demoHoldings},
	{ID: 1023, Name: "Ticker", Category: "finance", Summary: "Symbol, price, change; flashes on change.", Demo: demoTicker},
	{ID: 1024, Name: "TickerTape", Category: "finance", Summary: "Scrolling row of tickers.", Demo: demoTickerTape},
	{ID: 1025, Name: "Watchlist", Category: "finance", Summary: "Symbols with sparkline and change; cue Select.", Demo: demoWatchlist},
	{ID: 1026, Name: "OrderTicket", Category: "finance", Summary: "Buy and sell with quantity and price; cue Success.", Demo: demoOrderTicket},
	{ID: 1027, Name: "OrderBook", Category: "finance", Summary: "Bids and asks with depth bars; rows flash.", Demo: demoOrderBook},
	{ID: 1028, Name: "Depth", Category: "finance", Summary: "Cumulative bid and ask areas.", Demo: demoDepth},
	{ID: 1029, Name: "PriceAlert", Category: "finance", Summary: "Above or below a price; cue Notify.", Demo: demoPriceAlert},
	{ID: 1030, Name: "Converter", Category: "finance", Summary: "Amount between two currencies at a rate; cue Tick.", Demo: demoConverter},
	{ID: 1031, Name: "Invoice", Category: "finance", Summary: "Lines, tax, total and status.", Demo: demoInvoice},
	{ID: 1032, Name: "PaymentRequest", Category: "finance", Summary: "Amount, payer and pay; cue Success.", Demo: demoPaymentRequest},
	{ID: 1033, Name: "Bills", Category: "finance", Summary: "Due bills with pay; cue Success.", Demo: demoBills},
	{ID: 1034, Name: "Subscriptions", Category: "finance", Summary: "Recurring charges with next date.", Demo: demoSubscriptions},
	{ID: 1035, Name: "NetWorth", Category: "finance", Summary: "Assets minus debts over time.", Demo: demoNetWorth},
}

func init() { register(financeEntries...) }

func demoFinanceTransaction() finance.Transaction {
	return finance.Transaction{ID: "Whole Foods Market", Merchant: "Whole Foods Market", Category: "Groceries", Amount: -84.32, When: "Today", Icon: "shopping-cart"}
}

func demoBalance(log func(string)) {
	hidden := ui.NewSignal(false)
	ui.Column().Style(s.Width(380)).Children(func() {
		finance.Balance(12480.55, "USD", hidden, finance.BalanceOptions{Change: "+USD 1,240.00 since last month"}).
			OnChange(func() { log(fmt.Sprintf("hidden %v", hidden.Peek())) })
	})
}

func demoAccountCard(log func(string)) {
	ui.Column().Style(s.Width(380)).Children(func() {
		finance.AccountCard("Northwind Bank", "4821",
			finance.AccountCardOptions{Mask: "•••• •••• •••• %s", Holder: "MAYA CHEN", Expires: "09/29", Network: "VISA"})
	})
}

func demoTransactionList() []finance.Transaction {
	return []finance.Transaction{
		{ID: "Blue Bottle Coffee", Merchant: "Blue Bottle Coffee", Category: "Food & drink", Amount: -6.5, When: "Today", Icon: "coffee"},
		demoFinanceTransaction(),
		{ID: "Acme Robotics payroll", Merchant: "Acme Robotics payroll", Category: "Salary", Amount: 4200, When: "Yesterday", Icon: "briefcase"},
		{ID: "Lyft", Merchant: "Lyft", Category: "Transport", Amount: -18.4, When: "Yesterday", Icon: "car"},
		{ID: "Netflix", Merchant: "Netflix", Category: "Entertainment", Amount: -15.49, When: "Oct 22", Icon: "tv"},
	}
}

func demoTransactions(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Transactions(demoTransactionList(), "USD", finance.TransactionsOptions{Title: "Recent activity"})
	})
}

func demoTransactionRow(log func(string)) {
	ui.Column().Style(s.Width(420)).Children(func() { finance.TransactionRow(demoFinanceTransaction(), "USD") })
}

func demoSpending(log func(string)) {
	rows := []finance.Spend{{ID: "Housing", Category: "Housing", Amount: 1850}, {ID: "Groceries", Category: "Groceries", Amount: 520},
		{ID: "Dining out", Category: "Dining out", Amount: 340}, {ID: "Transport", Category: "Transport", Amount: 210}, {ID: "Entertainment", Category: "Entertainment", Amount: 120}}
	ui.Column().Style(s.Width(400)).Children(func() { finance.Spending(rows, "USD", finance.SpendingOptions{Title: "October spending"}) })
}

func demoBudget(log func(string)) {
	rows := []finance.BudgetItem{{ID: "Groceries", Category: "Groceries", Used: 420, Limit: 500}, {ID: "Dining out", Category: "Dining out", Used: 380, Limit: 300},
		{ID: "Shopping", Category: "Shopping", Used: 230, Limit: 250}, {ID: "Transport", Category: "Transport", Used: 150, Limit: 250}}
	ui.Column().Style(s.Width(400)).Children(func() { finance.Budget(rows, "USD", finance.BudgetOptions{}) })
}

func demoHoldings(log func(string)) {
	positions := []finance.Holding{
		{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Shares: 12, Price: 228.52, Change: 1.24},
		{ID: "MSFT", Symbol: "MSFT", Name: "Microsoft", Shares: 8, Price: 431.1, Change: -0.62},
		{ID: "NVDA", Symbol: "NVDA", Name: "NVIDIA", Shares: 20, Price: 138.07, Change: 3.41},
		{ID: "VTI", Symbol: "VTI", Name: "Vanguard Total Market", Shares: 30, Price: 284.9, Change: 0.35},
	}
	ui.Column().Style(s.Width(440)).Children(func() { finance.Holdings(positions, "USD", finance.HoldingsOptions{}) })
}

func demoTicker(log func(string)) {
	price, ticks := ui.NewSignal(228.52), 0
	ui.Column().Style(s.Width(380), s.Gap(12)).Children(func() {
		change := func() float64 { return 100 * (price.Get() - 225.74) / 225.74 }
		finance.Ticker("AAPL", price, change, "USD", finance.TickerOptions{Name: "Apple Inc."})
		button.Outline("Next tick", func() {
			ticks++
			price.Set(price.Peek() + []float64{0.84, -1.22, 0.37}[ticks%3])
			log(fmt.Sprintf("price %.2f", price.Peek()))
		})
	})
}

func demoTickerTape(log func(string)) {
	items := []finance.TickerItem{{ID: "AAPL", Symbol: "AAPL", Price: 228.52, Change: 1.24}, {ID: "MSFT", Symbol: "MSFT", Price: 431.1, Change: -0.62},
		{ID: "NVDA", Symbol: "NVDA", Price: 138.07, Change: 3.41}, {ID: "AMZN", Symbol: "AMZN", Price: 186.38, Change: 0.92},
		{ID: "TSLA", Symbol: "TSLA", Price: 218.85, Change: -2.17}, {ID: "GOOGL", Symbol: "GOOGL", Price: 165.27, Change: 0.48}}
	ui.Column().Style(s.Width(480)).Children(func() { finance.TickerTape(items, "USD") })
}

func demoWatchlist(log func(string)) {
	selected := ui.NewSignal("")
	items := []finance.WatchItem{
		{ID: "AAPL", Symbol: "AAPL", Name: "Apple", Price: 228.52, Change: 1.24, Points: []float64{221, 224, 223, 226, 225, 228.5}},
		{ID: "TSLA", Symbol: "TSLA", Name: "Tesla", Price: 218.85, Change: -2.17, Points: []float64{232, 228, 230, 224, 221, 218.9}},
		{ID: "AMZN", Symbol: "AMZN", Name: "Amazon", Price: 186.38, Change: 0.92, Points: []float64{182, 181, 184, 183, 185, 186.4}},
		{ID: "NVDA", Symbol: "NVDA", Name: "NVIDIA", Price: 138.07, Change: 3.41, Points: []float64{126, 129, 131, 130, 135, 138.1}},
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Watchlist(items, "USD", selected, finance.WatchlistOptions{}).OnChange(func() { log("selected " + selected.Peek()) })
	})
}

func demoOrderTicket(log func(string)) {
	quantity := ui.NewSignal(1)
	say := func(what string) func() { return func() { log(fmt.Sprintf("%s %d", what, quantity.Peek())) } }
	ui.Column().Style(s.Width(380)).Children(func() {
		finance.OrderTicket(quantity, 228.52, "USD", say("buy"), say("sell"), finance.OrderTicketOptions{Title: "Trade AAPL"}).
			OnChange(say("quantity"))
	})
}

func demoBook() (bids, asks []finance.BookLevel) {
	bids = []finance.BookLevel{{Price: 228.5, Amount: 120}, {Price: 228.48, Amount: 340}, {Price: 228.45, Amount: 90},
		{Price: 228.4, Amount: 510}, {Price: 228.35, Amount: 260}}
	asks = []finance.BookLevel{{Price: 228.54, Amount: 80}, {Price: 228.57, Amount: 260}, {Price: 228.6, Amount: 150},
		{Price: 228.65, Amount: 420}, {Price: 228.7, Amount: 310}}
	return bids, asks
}

func demoOrderBook(log func(string)) {
	bids, asks := demoBook()
	ui.Column().Style(s.Width(360)).Children(func() { finance.OrderBook(bids, asks, "USD", finance.OrderBookOptions{Title: "AAPL order book"}) })
}

func demoDepth(log func(string)) {
	bids, asks := demoBook()
	ui.Column().Style(s.Width(440)).Children(func() { finance.Depth(bids, asks, "USD", finance.DepthOptions{Title: "AAPL depth"}) })
}

func demoPriceAlert(log func(string)) {
	price, active := ui.NewSignal(224.1), ui.NewSignal(false)
	ui.Column().Style(s.Width(400), s.Gap(12)).Children(func() {
		finance.PriceAlert(finance.Above, 230, price, "USD", active, finance.PriceAlertOptions{}).OnChange(func() { log("triggered") })
		button.Outline("Simulate a rally", func() {
			price.Set(price.Peek() + 8)
			log(fmt.Sprintf("price %.2f", price.Peek()))
		})
	})
}

func demoConverter(log func(string)) {
	amount := ui.NewSignal("250")
	ui.Column().Style(s.Width(380)).Children(func() {
		finance.Converter(amount, 0.9214, "USD", "EUR", finance.ConverterOptions{}).
			OnChange(func() { log(fmt.Sprintf("amount %d chars", utf8.RuneCountInString(amount.Peek()))) })
	})
}

func demoInvoice(log func(string)) {
	lines := []finance.Charge{{ID: "Brand identity design", Label: "Brand identity design", Amount: 2400}, {ID: "Website build, 40 hours", Label: "Website build, 40 hours", Amount: 4800},
		{ID: "Hosting setup", Label: "Hosting setup", Amount: 250}}
	o := finance.InvoiceOptions{Tax: "Tax (8%)", To: "Acme Robotics", Date: "Issued Oct 15, 2026"}
	ui.Column().Style(s.Width(420)).Children(func() { finance.Invoice("INV-2026-0142", "Due Nov 14", lines, 596, "USD", o) })
}

func demoPaymentRequest(log func(string)) {
	paid := ui.NewSignal(false)
	ui.Column().Style(s.Width(380)).Children(func() {
		o := finance.PaymentRequestOptions{Note: "Dinner at Nopa, split three ways"}
		finance.PaymentRequest(42.5, "Daniel Okafor", "USD", paid, o).OnChange(func() { log("paid") })
	})
}

func demoBills(log func(string)) {
	paid := ui.NewSignalFunc([]string(nil), nil)
	bills := []finance.Bill{
		{ID: "Internet", Name: "Internet", Due: "Due Oct 20, overdue", Amount: 65, Icon: "wifi", Overdue: true},
		{ID: "Electricity", Name: "Electricity", Due: "Due Oct 28", Amount: 86.4, Icon: "zap"},
		{ID: "Rent", Name: "Rent", Due: "Due Nov 1", Amount: 2100, Icon: "house"},
		{ID: "Phone", Name: "Phone", Due: "Due Nov 4", Amount: 45, Icon: "smartphone"},
	}
	ui.Column().Style(s.Width(420)).Children(func() {
		finance.Bills(bills, paid, "USD", finance.BillsOptions{}).OnChange(func() { log(fmt.Sprintf("%d paid", len(paid.Peek()))) })
	})
}

func demoSubscriptions(log func(string)) {
	rows := []finance.Subscription{
		{ID: "Spotify", Name: "Spotify", Plan: "Premium Family", Next: "Nov 3", Amount: 16.99, Icon: "music"},
		{ID: "Netflix", Name: "Netflix", Plan: "Standard", Next: "Nov 12", Amount: 15.49, Icon: "tv"},
		{ID: "iCloud+", Name: "iCloud+", Plan: "200 GB", Next: "Nov 18", Amount: 2.99, Icon: "cloud"},
		{ID: "Equinox", Name: "Equinox", Plan: "Monthly", Next: "Nov 1", Amount: 49, Icon: "dumbbell"},
		{ID: "The New York Times", Name: "The New York Times", Plan: "Digital", Next: "Nov 21", Amount: 4, Icon: "newspaper"},
	}
	ui.Column().Style(s.Width(420)).Children(func() { finance.Subscriptions(rows, "USD", finance.SubscriptionsOptions{}) })
}

func demoNetWorth(log func(string)) {
	points := []finance.NetPoint{{ID: "May", Label: "May", Assets: 182000, Debts: 64000}, {ID: "Jun", Label: "Jun", Assets: 186500, Debts: 62800},
		{ID: "Jul", Label: "Jul", Assets: 184200, Debts: 61500}, {ID: "Aug", Label: "Aug", Assets: 191800, Debts: 60300},
		{ID: "Sep", Label: "Sep", Assets: 196400, Debts: 59100}, {ID: "Oct", Label: "Oct", Assets: 203900, Debts: 57800}}
	ui.Column().Style(s.Width(440)).Children(func() { finance.NetWorth(points, "USD", finance.NetWorthOptions{}) })
}
