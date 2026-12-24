package finance

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestBalance(t *testing.T) {
	hidden := ui.NewSignal(false)
	tt := show(t, func() { Balance(100, "USD", hidden, BalanceOptions{}) }, 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Hide balance")
	if !hidden.Peek() || !tt.HasText("••••") {
		t.Errorf("hidden %v texts %q", hidden.Peek(), tt.Texts())
	}
	cues(t, before, sound.Toggle)
}

func TestBalanceOverdraft(t *testing.T) {
	hidden := ui.NewSignal(false)
	tt := show(t, func() { Balance(-25, "USD", hidden, BalanceOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("USD -25.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAccountCard(t *testing.T) {
	tt := show(t, func() { AccountCard("My Bank", "1234", AccountCardOptions{}) }, 400, 220)
	settles(t, tt)
	if !tt.HasText("•••• 1234") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTransactions(t *testing.T) {
	tt := show(t, func() {
		Transactions([]Transaction{testTransaction()}, "USD", TransactionsOptions{})
	}, 500, 180)
	settles(t, tt)
	if !tt.HasText("Bookstore") || !tt.HasText("USD -24.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTransactionRow(t *testing.T) {
	tt := show(t, func() { TransactionRow(testTransaction(), "USD") }, 500, 180)
	settles(t, tt)
	if !tt.HasText("Books") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSpending(t *testing.T) {
	rows := []Spend{{ID: "Food", Category: "Food", Amount: 30}, {ID: "Books", Category: "Books", Amount: 10}}
	tt := show(t, func() { Spending(rows, "USD", SpendingOptions{}) }, 500, 250)
	settles(t, tt)
	if !tt.HasText("Food") || !tt.HasText("USD 30.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSpendingZero(t *testing.T) {
	rows := []Spend{{ID: "Food", Category: "Food", Amount: 0}, {ID: "Books", Category: "Books", Amount: 0}}
	tt := show(t, func() { Spending(rows, "USD", SpendingOptions{}) }, 500, 250)
	settles(t, tt)
	if !tt.HasText("USD 0.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDerivedOverflow(t *testing.T) {
	panics(t, "finance: Spending total overflows", func() {
		Spending([]Spend{{ID: "A", Category: "A", Amount: 1e308}, {ID: "B", Category: "B", Amount: 1e308}}, "USD", SpendingOptions{})
	})
	panics(t, "finance: Depth total overflows", func() {
		Depth([]BookLevel{{Price: 1, Amount: 1e308}, {Price: 2, Amount: 1e308}}, testLevels(), "USD", DepthOptions{})
	})
	panics(t, "finance: NetWorth range overflows", func() {
		NetWorth([]NetPoint{{ID: "A", Label: "A", Assets: 0, Debts: 1e308}, {ID: "B", Label: "B", Assets: 1e308}}, "USD", NetWorthOptions{})
	})
}

func TestBudget(t *testing.T) {
	rows := []BudgetItem{{ID: "Food", Category: "Food", Used: 120, Limit: 100}}
	tt := show(t, func() { Budget(rows, "USD", BudgetOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("USD 20.00 over") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestHoldings(t *testing.T) {
	positions := []Holding{{ID: "MYGO", Symbol: "MYGO", Shares: 2, Price: 50, Change: 1.5}}
	tt := show(t, func() { Holdings(positions, "USD", HoldingsOptions{}) }, 500, 180)
	settles(t, tt)
	if !tt.HasText("MYGO") || !tt.HasText("USD 100.00") || !tt.HasText("+1.50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTicker(t *testing.T) {
	price := ui.NewSignal(100.0)
	tt := show(t, func() { Ticker("MYGO", price, 1.5, "USD", TickerOptions{}) }, 500, 180)
	settles(t, tt)
	price.Set(110)
	tt.Frame()
	if !moving(tt) {
		t.Error("price change did not flash")
	}
}

func TestTickerTape(t *testing.T) {
	items := []TickerItem{{ID: "MYGO", Symbol: "MYGO", Price: 100, Change: 1.5}}
	tt := show(t, func() { TickerTape(items, "USD") }, 500, 180)
	tt.Frame()
	if !moving(tt) {
		t.Error("ticker tape stopped")
	}
}

func TestTickerTapeLongList(t *testing.T) {
	items := make([]TickerItem, 10)
	for i := range items {
		items[i] = TickerItem{ID: fmt.Sprint(i), Symbol: fmt.Sprintf("SYM%d", i), Price: 100, Change: 1}
	}
	tt := show(t, func() { TickerTape(items, "USD") }, 500, 180)
	tt.Advance(9600 * time.Millisecond)
	r, ok := tt.Find("SYM9")
	if !ok || r.X < 0 || r.X > 500 {
		t.Errorf("last symbol never arrived: %v", r)
	}
}

func TestTickerTapeWrap(t *testing.T) {
	items := make([]TickerItem, 10)
	for i := range items {
		items[i] = TickerItem{ID: fmt.Sprint(i), Symbol: fmt.Sprintf("SYM%d", i), Price: 100, Change: 1}
	}
	tt := show(t, func() { TickerTape(items, "USD") }, 500, 180)
	for tt.Advance(11900 * time.Millisecond); tt.Now().Sub(time.Unix(1_000_000, 0)) < 11984*time.Millisecond; {
		tt.Frame()
	}
	shown := func() float32 {
		for _, a := range tt.AccessAll() {
			if a.Name == "SYM1" && a.Bounds.W > 0 {
				return a.Bounds.X
			}
		}
		t.Fatalf("no SYM1 on the tape: %q", tt.Texts())
		return 0
	}
	first, before := rectOf(t, tt, "SYM1").X, shown()
	tt.Frame()
	if rectOf(t, tt, "SYM1").X < first+500 {
		t.Fatal("the tape did not start over")
	}
	// A frame moves it some 2.5 DIP.
	if delta := shown() - before; delta < -4 || delta > 0 {
		t.Errorf("cycle jumps by %v", delta)
	}
}

func TestWatchlist(t *testing.T) {
	selected := ui.NewSignal("")
	items := []WatchItem{{ID: "MYGO", Symbol: "MYGO", Price: 100, Change: 1.5, Points: []float64{1, 2, 1.5}}}
	tt := show(t, func() { Watchlist(items, "USD", selected, WatchlistOptions{}) }, 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "MYGO")
	if selected.Peek() != "MYGO" {
		t.Errorf("selected %q", selected.Peek())
	}
	cues(t, before, sound.Select)
}
