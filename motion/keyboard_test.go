package motion

import (
	"fmt"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A key dismisses once, soon, with or without motion.
func TestCardStackKeyCountsSoon(t *testing.T) {
	for name, still := range map[string]bool{"motion": false, "reduced": true} {
		t.Run(name, func(t *testing.T) {
			top, changes := ui.NewSignal(0), 0
			tt := uitest.Open(t, padded(func() {
				ui.Column().Style(s.Width(260)).Children(func() {
					CardStack(identity(3), same[int], top, func(i int) { ui.Text(fmt.Sprint("Card ", i)) }, CardStackOptions{}).
						OnChange(func() { changes++ })
				})
			}), 400, 400)
			tt.SetPreferences(ui.Preferences{ReduceMotion: still})
			press(tt, ui.KeyTab)
			tt.Key(0, ui.KeyRight)
			tt.Advance(600 * time.Millisecond)
			if top.Peek() != 1 {
				t.Fatalf("top %d after 600 ms", top.Peek())
			}
			tt.Advance(3 * time.Second)
			if top.Peek() != 1 || changes != 1 {
				t.Errorf("counted again: top %d, %d changes", top.Peek(), changes)
			}
		})
	}
}

// focused is the name of the element with the focus.
func focused(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a.Name
		}
	}
	return ""
}

func press(tt *ui.Tester, k ui.Key) {
	tt.Key(0, k)
	tt.Advance(2 * time.Second)
}

func TestCardStackDismissesByArrows(t *testing.T) {
	top, changes := ui.NewSignal(0), 0
	tt := uitest.Open(t, padded(func() {
		ui.Column().Style(s.Width(260)).Children(func() {
			CardStack(identity(3), same[int], top, func(i int) { ui.Text(fmt.Sprint("Card ", i)) }, CardStackOptions{}).
				OnChange(func() { changes++ })
		})
	}), 400, 400)
	press(tt, ui.KeyTab)
	for i, k := range []ui.Key{ui.KeyRight, ui.KeyLeft, ui.KeyRight} {
		if got, want := focused(tt), fmt.Sprint("Card ", i); got != want {
			t.Fatalf("focus on %q, want %q", got, want)
		}
		press(tt, k)
		if top.Peek() != i+1 || changes != i+1 {
			t.Fatalf("top %d after %d changes", top.Peek(), changes)
		}
	}
	// A restack leaves the focus where it is.
	top.Set(0)
	tt.Frame()
	if got := focused(tt); got != "" {
		t.Errorf("restack took the focus: %q", got)
	}
	press(tt, ui.KeyTab)
	if got := focused(tt); got != "Card 0" {
		t.Errorf("the only stop is the top card, not %q", got)
	}
}
