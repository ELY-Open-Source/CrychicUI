package overlay

import (
	"fmt"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// bright reports whether label's center shows the page background.
func bright(t *testing.T, tt *ui.Tester, label string) bool {
	t.Helper()
	p := middle(uitest.Find(t, tt, label))
	return is(tt, p.X, p.Y, ui.LightTheme().Background)
}

func TestTour(t *testing.T) {
	step, open, changed := ui.NewSignal("name"), ui.NewSignal(true), 0
	steps := []TourStep{{"name", "Name it", "Type a name."}, {"save", "Save it", "Keep your work."}}
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(40), s.Gap(200)).Children(func() {
			a, b := block("Name field", 120, 32), block("Save button", 120, 32)
			Tour("Intro", []ui.Element{a, b}, steps, step, open, TourOptions{OnChange: bump(&changed), OnClose: bump(&changed)})
		})
	}, 600, 600)
	uitest.Rests(t, tt, "Tour")
	if !bright(t, tt, "Name field") || bright(t, tt, "Save button") {
		t.Fatalf("step 1: the hole is not on the first anchor")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Next")
	if step.Peek() != "save" || !tt.Animating() {
		t.Fatalf("next: step %s, moving %v", step.Peek(), tt.Animating())
	}
	uitest.Rests(t, tt, "next")
	if bright(t, tt, "Name field") || !bright(t, tt, "Save button") {
		t.Errorf("step 2: the hole did not move to the second anchor")
	}
	uitest.Click(t, tt, "Done")
	if open.Peek() || changed != 2 {
		t.Errorf("done: open %v, changed %d", open.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	panics(t, `overlay: Tour "x" needs an anchor per step, a step and open`, func() {
		Tour("x", nil, steps, ui.NewSignal("name"), ui.NewSignal(true), TourOptions{})
	})
}

func TestPreviewPane(t *testing.T) {
	key := ui.NewSignal(-1)
	tt := uitest.Open(t, func() {
		PreviewPane("Preview", key.Get, PreviewPaneOptions{}, func() { ui.Text(fmt.Sprint("Item ", key.Peek())) })
	}, 400, 300)
	if !tt.HasText("Select an item to preview") {
		t.Fatalf("empty %q", tt.Texts())
	}
	key.Set(1)
	tt.Frame()
	uitest.Rests(t, tt, "first item")
	key.Set(2)
	tt.Frame()
	if !tt.HasText("Item 2") || !tt.Animating() {
		t.Fatalf("no cross-fade: %q", tt.Texts())
	}
	uitest.Rests(t, tt, "cross-fade")
	if tt.HasText("Item 1") {
		t.Errorf("old item stayed: %q", tt.Texts())
	}
	panics(t, `overlay: PreviewPane "x" needs content and a key or -1`, func() {
		PreviewPane("x", func() int { return -2 }, PreviewPaneOptions{}, func() {})
	})
}
