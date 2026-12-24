package typography

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

var longText = strings.Repeat("many wrapping words ", 20)

func TestClamp(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = Clamp(longText, 2, open, ClampOptions{}).OnChange(func() { changed++ })
	}, 240, 500)
	height := func() float32 { return root.LayoutBounds().H }
	closed := height()
	if closed <= 0 {
		t.Fatal("clamp has no closed height")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "More")
	tt.Advance(50 * time.Millisecond)
	if height() <= closed {
		t.Errorf("opening height stayed %v", height())
	}
	uitest.Settles(t, tt, "Clamp open")
	if !open.Peek() || changed != 1 || !tt.HasText("Less") || tt.HasText("More") {
		t.Errorf("open %v, changed %d, texts %q", open.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle)
	opened := height()
	if opened <= closed {
		t.Errorf("opened height %v, closed %v", opened, closed)
	}
	uitest.Click(t, tt, "Less")
	tt.Advance(50 * time.Millisecond)
	if height() <= closed || height() >= opened {
		t.Errorf("closing height %v, want %v to %v", height(), closed, opened)
	}
	uitest.Settles(t, tt, "Clamp close")
	if open.Peek() || changed != 2 || !tt.HasText("More") || height() != closed {
		t.Errorf("open %v, changed %d, height %v", open.Peek(), changed, height())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
}

func TestClampFollowsTheApp(t *testing.T) {
	open, changed, text := ui.NewSignal(false), 0, ui.NewSignal(longText)
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = Clamp(text, 2, open, ClampOptions{More: "Show all", Less: "Fold"}).OnChange(func() { changed++ })
	}, 240, 500)
	closed := root.LayoutBounds().H
	uitest.Find(t, tt, "Show all")
	open.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "Clamp opened by the app")
	if root.LayoutBounds().H <= closed || !tt.HasText("Fold") || changed != 0 {
		t.Errorf("height %v from %v, %d edits, texts %q", root.LayoutBounds().H, closed, changed, tt.Texts())
	}
	text.Set("Short")
	tt.Frame()
	uitest.Settles(t, tt, "Clamp text")
	if root.LayoutBounds().H >= closed || !tt.HasText("Short") {
		t.Errorf("height %v, texts %q after a short text", root.LayoutBounds().H, tt.Texts())
	}
}

func TestClampValidation(t *testing.T) {
	const bad = "typography: Clamp needs lines and open"
	refuses(t, bad, func() { Clamp("Text", 0, ui.NewSignal(false), ClampOptions{}) })
	refuses(t, bad, func() { Clamp("Text", 2, nil, ClampOptions{}) })
}
