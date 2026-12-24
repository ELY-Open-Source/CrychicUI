package finance

import (
	"fmt"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// show opens view inset in its own window.
func show(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, uitest.Padded(view), width, height)
}

func moving(tt *ui.Tester) bool { return tt.Animating() || tt.FrameRequested() }

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	uitest.Rests(t, tt, "card")
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

func baseline() []sound.Cue { return uitest.Baseline() }

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	uitest.Cues(t, before, want...)
}

func rectOf(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	return uitest.Find(t, tt, name)
}

// swapUnderPress presses at r, reorders, then releases there.
func swapUnderPress(tt *ui.Tester, r ui.Rect, swap func()) {
	tt.PressButton(r.Center(), 0, 1)
	tt.Frame()
	swap()
	tt.Frame()
	tt.ReleaseButton(r.Center(), 0)
	tt.Frame()
}

// panics checks the whole message as view is first built.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.Render(view, 500, 600, 1) })
}

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

func categories(names ...string) []Category {
	var out []Category
	for _, name := range names {
		out = append(out, Category{name, name})
	}
	return out
}

func badPair(pair string) string {
	return fmt.Sprintf("finance: ExchangeRate %q needs a BASE/QUOTE pair, a positive rate and a finite change", pair)
}

func testTransaction() Transaction {
	return Transaction{ID: "Bookstore", Merchant: "Bookstore", Category: "Books", Amount: -24}
}

func testLevels() []BookLevel {
	return []BookLevel{{Price: 99, Amount: 2}, {Price: 98, Amount: 4}}
}

func testAsks() []BookLevel {
	return []BookLevel{{Price: 101, Amount: 3}, {Price: 102, Amount: 1}}
}
