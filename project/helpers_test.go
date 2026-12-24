package project

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// epoch is when a tester's clock starts.
var epoch = time.Unix(1_000_000, 0)

// open shows view padded, once its arrival is over.
func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	uitest.Settles(t, tt, "arrival")
	return tt
}

// fresh shows view padded, without waiting.
func fresh(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := uitest.Open(t, uitest.Padded(view), width, height)
	tt.Frame()
	return tt
}

// narrow lays view out 320 DIP wide.
func narrow(view func()) func() { return func() { ui.Column().Style(s.Width(320)).Children(view) } }

// list is a caller's list; every Set wakes its readers.
func list[T any](items ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(items, nil) }

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	uitest.Click(t, tt, name)
	tt.Frame()
}

func center(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

// drag moves the pointer from one point to another, pressed.
func drag(tt *ui.Tester, from, to ui.Point) {
	tt.PressButton(from, 0, 1)
	tt.MoveTo(ui.Point{X: (from.X + to.X) / 2, Y: (from.Y + to.Y) / 2})
	tt.MoveTo(to)
	tt.ReleaseButton(to, 0)
	tt.Frame()
}

// below is a spot in the lane under its title.
func below(r ui.Rect) ui.Point { return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H + 20} }

// panics wants a panic whose message holds want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 600, 500, 1)
}

// swapUnderPress presses name, reorders, then releases there.
func swapUnderPress(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := center(uitest.Find(t, tt, name))
	tt.PressButton(at, 0, 1)
	reorder()
	tt.Frame()
	tt.ReleaseButton(at, 0)
	tt.Frame()
}

// swapped is the list with its first two items exchanged.
func swapped[T any](l *ui.Signal[[]T]) {
	all := append([]T(nil), l.Peek()...)
	all[0], all[1] = all[1], all[0]
	l.Set(all)
}

// shows checks for texts shown exactly so.
func shows(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !tt.HasExactText(text) {
			t.Errorf("missing %q in %q", text, tt.Texts())
		}
	}
}

func has(t *testing.T, tt *ui.Tester, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !tt.HasText(text) {
			t.Errorf("missing %q in %q", text, tt.Texts())
		}
	}
}

func testTask() Task {
	return Task{ID: "T-1", Title: "Ship UI", Assignee: "Ana", Due: "Friday", Labels: []string{"UI"}}
}

func still[T any](v T) func() T { return func() T { return v } }
