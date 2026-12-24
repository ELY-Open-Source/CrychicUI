package chart

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestWheelShrinks(t *testing.T) {
	n, at := ui.NewSignal(3), none()
	tt := uitest.Open(t, func() {
		Pie("Users", func() []string { return []string{"a", "b", "c"}[:n.Get()] },
			func() []float64 { return []float64{1, 1, 1}[:n.Get()] }, at, PieOptions{})
	}, 500, 500)
	uitest.Settles(t, tt, "pie")
	tt.Key(0, ui.KeyTab)
	for range 3 {
		tt.Key(0, ui.KeyRight)
	}
	tt.Frame()
	n.Set(2)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at.Peek() != -1 {
		t.Errorf("a gone part was picked: %d", at.Peek())
	}
}

func TestRestingPointerKeepsKeys(t *testing.T) {
	at := none()
	tt := uitest.Open(t, func() { Pie("Users", []string{"a", "b", "c"}, []float64{1, 1, 1}, at, PieOptions{}) }, 500, 500)
	uitest.Settles(t, tt, "pie")
	r := uitest.Find(t, tt, "Users")
	tt.MoveTo(pt(r.X+r.W/2+30, r.Y+r.W/2-40))
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	for range 3 {
		tt.Frame()
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if at.Peek() != 1 {
		t.Errorf("Enter picked %d, want the key's 1", at.Peek())
	}
}

func TestWheelClickHitsPointer(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyRight, ui.KeyEscape} {
		at := none()
		tt := uitest.Open(t, func() { Pie("Users", []string{"a", "b", "c"}, []float64{1, 1, 1}, at, PieOptions{}) }, 500, 500)
		uitest.Settles(t, tt, "pie")
		r := uitest.Find(t, tt, "Users")
		p := pt(r.X+r.W/2+30, r.Y+r.W/2-40)
		tt.MoveTo(p)
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		tt.Key(0, key)
		tt.Frame()
		before := uitest.Baseline()
		for range 2 {
			tt.ClickAt(p)
		}
		if at.Peek() != 0 {
			t.Errorf("after %v a click picked %d, want 0", key, at.Peek())
		}
		uitest.Cues(t, before, sound.Select, sound.Select)
	}
}

func TestPieOutside(t *testing.T) {
	at := none()
	tt := uitest.Open(t, func() { Pie("Users", []string{"a", "b"}, []float64{1, 1}, at, PieOptions{}) }, 500, 500)
	uitest.Settles(t, tt, "pie")
	at.Set(1)
	tt.Frame()
	tt.Advance(30 * time.Millisecond)
	uitest.Settles(t, tt, "lift")
}
