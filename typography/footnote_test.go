package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

const (
	noteText    = "A supporting note"
	badFootnote = "typography: Footnote needs a number and open state"
)

func openFootnote(t *testing.T, open *ui.Signal[bool], changed *int) *ui.Tester {
	return uitest.Open(t, func() { Footnote(1, noteText, open).OnChange(func() { *changed++ }) }, 400, 200)
}

func TestFootnote(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := openFootnote(t, open, &changed)
	check := func(what string, on bool, edits int) {
		t.Helper()
		tt.Advance(2 * time.Second)
		if open.Peek() != on || changed != edits || tt.HasText(noteText) != on {
			t.Errorf("%s: open %v, %d edits, texts %q; want %v and %d", what, open.Peek(), changed, tt.Texts(), on, edits)
		}
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Footnote 1")
	check("click", true, 1)
	uitest.Cues(t, before, sound.Open)
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	check("press outside", false, 2)
	uitest.Cues(t, before, sound.Open)
	uitest.Click(t, tt, "Footnote 1")
	check("second click", true, 3)
	uitest.Click(t, tt, "Footnote 1")
	check("click while open", false, 4)
	uitest.Click(t, tt, "Footnote 1")
	tt.Key(0, ui.KeyEscape)
	check("Escape", false, 6)
}

func TestFootnoteFollowsTheApp(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := openFootnote(t, open, &changed)
	for _, on := range []bool{true, false} {
		open.Set(on)
		tt.Frame()
		tt.Advance(2 * time.Second)
		if tt.HasText(noteText) != on || changed != 0 {
			t.Errorf("set to %v: %d edits, texts %q", on, changed, tt.Texts())
		}
	}
}

func TestFootnoteKeptOpen(t *testing.T) {
	open := ui.NewSignal(true)
	tt := uitest.Open(t, func() { Footnote(1, noteText, open).OnChange(func() { open.Set(true) }) }, 400, 200)
	for range 2 {
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if !open.Peek() || !tt.HasText(noteText) {
			t.Errorf("open %v, texts %q after a refused close", open.Peek(), tt.Texts())
		}
	}
}

func TestFootnoteValidation(t *testing.T) {
	refuses(t, badFootnote, func() { Footnote(0, "Note", ui.NewSignal(false)) })
	refuses(t, badFootnote, func() { Footnote(1, "Note", nil) })
}
