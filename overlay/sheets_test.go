package overlay

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestDrawer(t *testing.T) {
	open, closed := ui.NewSignal(false), 0
	view := func() { Drawer("Filters", open, DrawerOptions{OnClose: bump(&closed)}, func() { ui.Text("Price") }) }
	tt := uitest.Open(t, view, 800, 500)
	before := uitest.Baseline()
	turn(tt, open, true)
	if !tt.HasText("Price") || !tt.Animating() {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "Drawer")
	if r := uitest.Find(t, tt, "Filters"); r.X < 400 {
		t.Errorf("not at the end: %+v", r)
	}
	tt.ClickAt(ui.Point{X: 40, Y: 250})
	tt.Frame()
	if open.Peek() || closed != 1 {
		t.Fatalf("outside click: open %v, closed %d", open.Peek(), closed)
	}
	uitest.Cues(t, before, sound.Open, sound.Close)

	open = ui.NewSignal(true)
	tr := uitest.Open(t, view, 800, 500)
	tr.SetDirection(ui.RightToLeft)
	uitest.Rests(t, tr, "right to left")
	if r := uitest.Find(t, tr, "Filters"); r.X > 400 {
		t.Errorf("right to left: not at the start: %+v", r)
	}
}

func TestBottomSheet(t *testing.T) {
	open, snap, changed := ui.NewSignal(true), ui.NewSignal(0), 0
	tt := uitest.Open(t, func() {
		BottomSheet("Details", open, snap, BottomSheetOptions{OnChange: bump(&changed), OnClose: bump(&changed)}, func() { ui.Text("Notes") })
	}, 600, 700)
	uitest.Rests(t, tt, "BottomSheet")
	low := uitest.Find(t, tt, "Notes").Y
	before := uitest.Baseline()
	tt.Key(0, ui.KeyUp)
	uitest.Rests(t, tt, "Up")
	if snap.Peek() != 1 || uitest.Find(t, tt, "Notes").Y >= low {
		t.Fatalf("Up: snap %d, notes at %v (was %v)", snap.Peek(), uitest.Find(t, tt, "Notes").Y, low)
	}
	drag := func(step float32, hold time.Duration) {
		p := middle(uitest.Find(t, tt, "Details"))
		tt.Press(p, 0)
		for i := 1; i <= 8; i++ {
			tt.Advance(16 * time.Millisecond)
			tt.MoveTo(ui.Point{X: p.X, Y: p.Y + float32(i)*step})
		}
		tt.Advance(hold)
		tt.Release(ui.Point{X: p.X, Y: p.Y + 8*step})
	}
	drag(15, 300*time.Millisecond)
	uitest.Rests(t, tt, "dragged down")
	if snap.Peek() != 0 || !open.Peek() {
		t.Fatalf("drag: snap %d, open %v", snap.Peek(), open.Peek())
	}
	drag(40, 0)
	uitest.Rests(t, tt, "dragged away")
	if open.Peek() || changed != 3 {
		t.Errorf("close: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe, sound.Swipe)
	panics(t, `overlay: BottomSheet "x" heights must be finite, positive and rising`, func() {
		BottomSheet("x", ui.NewSignal(true), ui.NewSignal(0), BottomSheetOptions{Heights: []float32{300, 100}}, func() {})
	})
}

func TestTopSheet(t *testing.T) {
	open := ui.NewSignal(false)
	tt := uitest.Open(t, func() { TopSheet("Search", open, TopSheetOptions{}, func() { ui.Text("Query") }) }, 600, 500)
	before := uitest.Baseline()
	turn(tt, open, true)
	if !tt.HasText("Query") || !tt.Animating() {
		t.Fatalf("did not drop: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "TopSheet")
	if r := uitest.Find(t, tt, "Search"); r.Y > 100 {
		t.Errorf("not at the top: %+v", r)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Peek() {
		t.Error("Escape did not close")
	}
	uitest.Cues(t, before, sound.Open)
}

func TestInspector(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	props := []Prop{{"w", "Width", "320"}, {"h", "Height", "240"}}
	tt := uitest.Open(t, func() {
		ui.Text("Canvas")
		Inspector("Layer", props, open, InspectorOptions{}).OnChange(bump(&changed))
	}, 800, 500)
	before := uitest.Baseline()
	turn(tt, open, true)
	if !tt.HasText("240") || !tt.Animating() {
		t.Fatalf("did not slide in: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "Inspector")
	if r := uitest.Find(t, tt, "Layer"); r.X < 400 {
		t.Errorf("not on the right: %+v", r)
	}
	uitest.Click(t, tt, "Close")
	if open.Peek() || changed != 1 {
		t.Errorf("close: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open)
	panics(t, `overlay: Inspector "x" props need names`, func() {
		Inspector("x", []Prop{{"a", "", "1"}}, ui.NewSignal(true), InspectorOptions{})
	})
}
