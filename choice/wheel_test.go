package choice

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// months opens a wheel of six months on Jan.
func months(t *testing.T, sel *ui.Signal[string], changed func()) (*ui.Tester, ui.Element) {
	t.Helper()
	var el ui.Element
	tt := uitest.Open(t, uitest.Padded(func() {
		el = Wheel("Month", []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}, sel).OnChange(changed)
	}), 300, 300)
	return tt, el
}

// drag moves wheel up three rows; slow kills the throw.
func drag(tt *ui.Tester, wheel ui.Element, slow bool) {
	r := wheel.LayoutBounds()
	at := point(r, 0.5, 0.5)
	tt.Press(at, 0)
	for range 6 {
		at.Y -= r.H / 10
		tt.MoveTo(at)
	}
	if slow {
		tt.Advance(300 * time.Millisecond)
	}
	tt.Release(at)
}

// A caller hears a refused or corrected edit once.
func TestWheelTakesTheCallersAnswer(t *testing.T) {
	slow := func(tt *ui.Tester, el ui.Element) { drag(tt, el, true) }
	fling := func(tt *ui.Tester, el ui.Element) { drag(tt, el, false) }
	key := func(tt *ui.Tester, _ ui.Element) {
		tt.Focus("Month")
		tt.Key(0, ui.KeyDown)
	}
	ran := 0
	for _, p := range []struct {
		name         string
		edit         func(tt *ui.Tester, wheel ui.Element)
		answer, want string
	}{
		{"slow drag taken", slow, "", "Apr"},
		{"slow drag refused", slow, "Jan", "Jan"},
		{"slow drag corrected", slow, "Feb", "Feb"},
		{"fling taken", fling, "", "Jun"},
		{"fling refused", fling, "Jan", "Jan"},
		{"fling corrected", fling, "Feb", "Feb"},
		{"key taken", key, "", "Feb"},
		{"key refused", key, "Jan", "Jan"},
		{"key corrected", key, "Mar", "Mar"},
	} {
		ran++
		sel, changes := ui.NewSignal("Jan"), 0
		tt, el := months(t, sel, func() {
			changes++
			if p.answer != "" {
				sel.Set(p.answer)
			}
		})
		p.edit(tt, el)
		uitest.Rests(t, tt, p.name)
		if changes != 1 || sel.Peek() != p.want {
			t.Errorf("%s: %s after %d changes, want %s after 1", p.name, sel.Peek(), changes, p.want)
		}
		if d := el.Bounds().Center().Y - uitest.Find(t, tt, p.want).Center().Y; d < -1 || d > 1 {
			t.Errorf("%s: %s rests %v off the middle", p.name, p.want, d)
		}
		before := uitest.Baseline()
		sel.Set("May")
		tt.Frame()
		uitest.Rests(t, tt, p.name)
		centered(t, tt, el, "May")
		uitest.Cues(t, before)
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// A press holds a gliding wheel where it catches it.
func TestWheelHoldsWhereCaught(t *testing.T) {
	sel := ui.NewSignal("Jan")
	changes, changed := count()
	tt, el := months(t, sel, changed)
	y := func() float32 { return uitest.Find(t, tt, "Jan").Center().Y }
	at, start := point(el.LayoutBounds(), 0.5, 0.5), y()
	sel.Set("Jun")
	tt.Frame()
	tt.Advance(120 * time.Millisecond)
	before := uitest.Baseline()
	tt.Press(at, 0)
	caught := y()
	if caught >= start || caught <= start-5*32 {
		t.Fatalf("caught at %v, not on the way from %v", caught, start)
	}
	tt.Advance(time.Second)
	if got := y(); got != caught {
		t.Errorf("the held wheel went from %v to %v", caught, got)
	}
	at.Y -= 10
	tt.MoveTo(at)
	if d := caught - y(); d < 5 || d > 11 {
		t.Errorf("a move of 10 moved the wheel by %v", d)
	}
	if sel.Peek() != "Apr" || *changes != 1 {
		t.Errorf("the catch gave %s, changes %d, want Apr and 1", sel.Peek(), *changes)
	}
	at.Y -= 22
	tt.MoveTo(at)
	tt.Advance(300 * time.Millisecond)
	tt.Release(at)
	uitest.Rests(t, tt, "Wheel")
	centered(t, tt, el, "May")
	if sel.Peek() != "May" || *changes != 2 {
		t.Errorf("a row further gave %s, changes %d, want May and 2", sel.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick)
}
