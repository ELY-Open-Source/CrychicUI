package schedule

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// epoch is the time a Tester starts at.
var epoch = time.Unix(1_000_000, 0).UTC()

func open(t *testing.T, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return uitest.Open(t, uitest.Padded(view), width, height)
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	uitest.Rests(t, tt, "schedule")
}

// clicked clicks name and checks the cues it plays.
func clicked(t *testing.T, tt *ui.Tester, name string, want ...sound.Cue) {
	t.Helper()
	before := uitest.Baseline()
	uitest.Click(t, tt, name)
	uitest.Cues(t, before, want...)
}

func texts(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	for _, s := range want {
		if !tt.HasText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
}

func hides(t *testing.T, tt *ui.Tester, gone ...string) {
	t.Helper()
	for _, s := range gone {
		if tt.HasText(s) {
			t.Errorf("%q in %q", s, tt.Texts())
		}
	}
}

func holds[T comparable](t *testing.T, what string, v *ui.Signal[T], want T) {
	t.Helper()
	if got := v.Peek(); got != want {
		t.Errorf("%s: %v, want %v", what, got, want)
	}
}

// panics wants a panic whose message holds want.
func panics(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 500, 400, 1)
}

// drag presses name's box at down, then moves dy.
func drag(t *testing.T, tt *ui.Tester, name string, down, dy float32) {
	t.Helper()
	r := uitest.Find(t, tt, name)
	at := ui.Point{X: r.X + r.W/2, Y: r.Y + down}
	tt.Press(at, 0)
	at.Y += dy
	tt.MoveTo(at)
	tt.Release(at)
	tt.Frame()
}

func lists[T any](v ...T) *ui.Signal[[]T] { return ui.NewSignalFunc(v, nil) }

// counted counts the edits root reports.
func counted(n *int, root ui.Element) { root.OnChange(func() { *n++ }) }

func at(day, hour, minute int) time.Time {
	return time.Date(2026, 10, day, hour, minute, 0, 0, time.UTC)
}

func ev(id string, start, end time.Time) Event {
	return Event{ID: id, Title: id, Start: start, End: end}
}

func testEvent() Event {
	return Event{ID: "e1", Title: "Design review", Place: "Room A", Start: at(23, 10, 0), End: at(23, 11, 0)}
}

func testDays() []time.Time { return daysIn(time.UTC) }

func daysIn(loc *time.Location) []time.Time {
	days := make([]time.Time, 7)
	for i := range days {
		days[i] = time.Date(2026, 10, 19+i, 0, 0, 0, 0, loc)
	}
	return days
}

func newYork(t *testing.T) *time.Location {
	t.Helper()
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	return ny
}
