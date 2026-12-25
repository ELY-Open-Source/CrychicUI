package media

import (
	"image"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// tabTo presses Tab until name holds the focus.
func tabTo(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	for range 30 {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused(name) {
			return
		}
	}
	t.Fatalf("Tab never reaches %q", name)
}

// hit sends one key and lets its effects show.
func hit(tt *ui.Tester, mods ui.Modifiers, key ui.Key) {
	tt.Key(mods, key)
	tt.Advance(time.Second)
}

// clean fails on MyGo's diagnostics.
func clean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if n := len(tt.Untracked()) + len(tt.OwnedWrites()) + len(tt.StaticEffects()) + len(tt.StoreWrites()); n != 0 {
		t.Errorf("diagnostics: %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites())
	}
}

func TestGalleryClosesOnOneEscape(t *testing.T) {
	shot := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	photos := ui.NewSignalFunc([]Photo{{ID: "a", Image: shot}, {ID: "b", Image: shot}}, nil)
	open, changes := ui.NewSignal(""), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		Gallery("Trip", photos, open, GalleryOptions{}).OnChange(func() { changes++ })
	}), 600, 600)
	tt.Advance(2 * time.Second)
	tabTo(t, tt, "Photo 1")
	shut := func(from string) {
		t.Helper()
		before := changes
		hit(tt, 0, ui.KeyEscape)
		if open.Peek() != "" || changes != before+1 || !tt.Focused("Photo 1") {
			t.Errorf("%s: open %q after one Escape, %d changes, on the tile %v",
				from, open.Peek(), changes-before, tt.Focused("Photo 1"))
		}
	}
	// Enter on opening presses Close.
	hit(tt, 0, ui.KeyEnter)
	if !tt.Focused("Close") {
		t.Error("the focus does not open on Close")
	}
	hit(tt, 0, ui.KeyEnter)
	if open.Peek() != "" {
		t.Errorf("open %q after Enter twice", open.Peek())
	}
	hit(tt, 0, ui.KeyEnter)
	shut("Close as opened")
	for _, name := range []string{"Close", "Next", "Previous"} {
		hit(tt, 0, ui.KeyEnter)
		// Tab away and back, so that the button's tip shows.
		hit(tt, 0, ui.KeyTab)
		tabTo(t, tt, name)
		tt.Advance(2 * time.Second)
		shut(name)
	}
	clean(t, tt)
}
