package code

import (
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCommandLineKeepsFocusAsHistoryAppears(t *testing.T) {
	history := ui.NewSignalFunc([]Command(nil), slices.Equal[[]Command])
	draft := ui.NewSignal("")
	tt := open(t, 500, 400, func() {
		CommandLine("Shell", history, draft, func(s string) { history.Set(append(slices.Clone(history.Peek()), Command{Text: s})) },
			CommandLineOptions{Run: "Execute"})
	})
	uitest.Find(t, tt, "Execute")
	uitest.Click(t, tt, "Run a command")
	tt.Type("pwd")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Type("ls")
	tt.Frame()
	if len(history.Peek()) != 1 || draft.Peek() != "ls" {
		t.Errorf("history %v draft %q: the input lost focus", history.Peek(), draft.Peek())
	}
}

func TestCodeEditorKeepsFocusAsBarAppears(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("")}
	name := ui.NewSignal("")
	tt := open(t, 500, 400, func() { CodeEditor(st, CodeEditorOptions{Name: name.Get}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("x")
	tt.Frame()
	name.Set("main.go")
	tt.Frame()
	shows(t, tt, "main.go")
	tt.Type("y")
	tt.Frame()
	if got := st.Buffer.String(); got != "xy" {
		t.Errorf("buffer %q: the editor lost focus", got)
	}
}

// swapUnderPress presses at, reorders, then releases there.
func swapUnderPress(tt *ui.Tester, r ui.Rect, swap func()) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	swap()
	tt.Frame()
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
}

// swapped is a signal's two items the other way round.
func swapped[T any](list *ui.Signal[[]T]) func() {
	return func() { now := list.Peek(); list.Set([]T{now[1], now[0]}) }
}

func TestRowsKeepIdentityAcrossReorder(t *testing.T) {
	frames := ui.NewSignalFunc([]StackFrame{{ID: "a", Func: "Widget::f()", File: "const a.cpp", Line: 10},
		{ID: "b", Func: "Widget::f() const", File: "a.cpp", Line: 10}}, slices.Equal[[]StackFrame])
	current := ui.NewSignal("a")
	cs := open(t, 500, 300, func() { CallStack("Stack", frames, current) })
	swapUnderPress(cs, uitest.Find(t, cs, "Widget::f() const"), swapped(frames))
	if current.Peek() != "a" {
		t.Errorf("call stack chose the row that slid under the pointer: %q", current.Peek())
	}

	problems := ui.NewSignalFunc([]Problem{{ID: "a", File: "a.go", Line: 3, Message: "first"}, {ID: "b", File: "a.go", Line: 9, Message: "second"}},
		slices.Equal[[]Problem])
	picked := ui.NewSignal("")
	ps := open(t, 500, 300, func() { Problems("Problems", problems, picked, ProblemsOptions{}) })
	swapUnderPress(ps, uitest.Find(t, ps, "second"), swapped(problems))
	if picked.Peek() != "" {
		t.Errorf("problems chose the row that slid under the pointer: %q", picked.Peek())
	}

	symbols := ui.NewSignalFunc([]Symbol{{ID: "a", Kind: SymFunc, Name: "Open", Line: 3}, {ID: "b", Kind: SymFunc, Name: "Shut", Line: 9}},
		slices.Equal[[]Symbol])
	chosen := ui.NewSignal("")
	os := open(t, 500, 300, func() { Outline("Outline", symbols, chosen, OutlineOptions{}) })
	swapUnderPress(os, uitest.Find(t, os, "Shut"), swapped(symbols))
	if chosen.Peek() != "" {
		t.Errorf("outline chose the row that slid under the pointer: %q", chosen.Peek())
	}
}

func TestCodeTabsScrollToEveryTab(t *testing.T) {
	var files []CodeFile
	for _, n := range []string{"invoice_reminders.go", "invoice_reminders_test.go", "payment_retries.go", "ledger_snapshots.go"} {
		files = append(files, CodeFile{ID: n, Name: n, Lang: "go", Code: "package billing // " + strings.TrimSuffix(n, ".go")})
	}
	current := ui.NewSignal(files[0].ID)
	tt := open(t, 600, 300, func() {
		ui.Column().Style(s.Width(320)).Children(func() { CodeTabs(files, current) })
	})
	first, last := uitest.Find(t, tt, "invoice_reminders.go"), uitest.Find(t, tt, "ledger_snapshots.go")
	if last.X+last.W <= 330 {
		t.Fatalf("tabs fit; the test needs overflow: %v", last)
	}
	tt.Scroll(ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}, 600, 0)
	uitest.Rests(t, tt, "tabs")
	last = uitest.Find(t, tt, "ledger_snapshots.go")
	if last.X+last.W > 331 {
		t.Fatalf("last tab still cut off at %v", last.X+last.W)
	}
	uitest.Click(t, tt, "ledger_snapshots.go")
	if current.Peek() != "ledger_snapshots.go" {
		t.Errorf("current %q", current.Peek())
	}
}
