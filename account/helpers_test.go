package account

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// show opens view, padded, and waits for its arrival.
func show(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// narrow puts a view in a 320-DIP column.
func narrow(view func()) func() {
	return func() { ui.Column().Style(s.Width(320)).Children(view) }
}

func panics(t *testing.T, want string, view func()) {
	t.Helper()
	uitest.Panics(t, want, func() { ui.NewTester(view, 600, 600).Close() })
}

// state is a signal over a list.
func state[T comparable](items ...T) *ui.Signal[[]T] {
	return ui.NewSignalFunc(items, slices.Equal[[]T])
}

// flip swaps the first two items as a new list.
func flip[T any](list *ui.Signal[[]T]) func() {
	return func() {
		next := slices.Clone(list.Peek())
		next[0], next[1] = next[1], next[0]
		list.Set(next)
	}
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	tt.Press(at, 0)
	reorder()
	tt.Frame()
	tt.Release(at)
	tt.Frame()
}

// clears fails when text reaches into the action's box.
func clears(t *testing.T, tt *ui.Tester, text, action string) {
	t.Helper()
	m, b := uitest.Find(t, tt, text), uitest.Find(t, tt, action)
	if m.X+m.W > b.X+0.5 {
		t.Errorf("%q ends at %.1f, over %q at %.1f", text, m.X+m.W, action, b.X)
	}
}

// typed clicks the field name and types text.
func typed(t *testing.T, tt *ui.Tester, name, text string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Type(text)
	tt.Frame()
}

func fieldValue(tt *ui.Tester, name string) string {
	a, _ := tt.AccessByRole(ui.RoleTextField, name)
	return a.Value
}
