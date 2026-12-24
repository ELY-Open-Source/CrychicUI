package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestReadMore(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	var root ui.Element
	tt := uitest.Open(t, func() {
		root = ReadMore(longText, 2, open, ReadMoreOptions{}).OnChange(func() { changed++ })
	}, 240, 500)
	height := func() float32 { return root.LayoutBounds().H }
	closed, before := height(), uitest.Baseline()
	uitest.Click(t, tt, "Read more")
	tt.Advance(50 * time.Millisecond)
	if height() <= closed {
		t.Errorf("opening height stayed %v", height())
	}
	uitest.Settles(t, tt, "ReadMore")
	if !open.Peek() || changed != 1 || tt.HasText("Read more") {
		t.Errorf("open %v, changed %d, texts %q", open.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap)
	if height() <= closed {
		t.Errorf("opened height %v, closed %v", height(), closed)
	}
}

func TestReadMoreFollowsTheApp(t *testing.T) {
	open, changed := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		ReadMore(longText, 2, open, ReadMoreOptions{Label: "Whole text"}).OnChange(func() { changed++ })
	}, 240, 500)
	text := uitest.Find(t, tt, longText)
	half := text.H / 2
	line := func(i float32) int { return darkness(tt, ui.Rect{X: text.X, Y: text.Y + i*half, W: text.W, H: half}) }
	if line(1) >= line(0)*3/4 {
		t.Errorf("the clamped tail does not fade: %d under %d", line(1), line(0))
	}
	for _, on := range []bool{true, false} {
		open.Set(on)
		tt.Frame()
		uitest.Settles(t, tt, "ReadMore set by the app")
		if faded := line(1) < line(0)*3/4; faded == on || tt.HasText("Whole text") == on || changed != 0 {
			t.Errorf("open %v: faded %v, %d edits, texts %q", on, faded, changed, tt.Texts())
		}
	}
}

func TestReadMoreGlidesAsItsTextGrows(t *testing.T) {
	text, open := ui.NewSignal("Short"), ui.NewSignal(false)
	var root ui.Element
	tt := uitest.Open(t, func() { root = ReadMore(text, 6, open, ReadMoreOptions{}) }, 240, 500)
	button := func() float32 { return uitest.Find(t, tt, "Read more").Y }
	first := button()
	text.Set(longText)
	tt.Frame()
	last := first
	for i := range 6 {
		y := button()
		if i == 0 && y > first+4 || i > 0 && y <= last {
			t.Fatalf("frame %d: button at %v after %v, from %v", i, y, last, first)
		}
		last = y
		tt.Advance(16 * time.Millisecond)
	}
	uitest.Settles(t, tt, "ReadMore text")
	if y := button(); y <= last || y <= uitest.Find(t, tt, longText).H {
		t.Errorf("button rests at %v, last seen at %v", y, last)
	}
	// Losing the button makes no jump up.
	closed := root.LayoutBounds().H
	uitest.Click(t, tt, "Read more")
	tt.Frame()
	if h := root.LayoutBounds().H; h < closed {
		t.Errorf("%v high right after the click, %v before", h, closed)
	}
}

func TestReadMoreValidation(t *testing.T) {
	const bad = "typography: ReadMore needs lines and open state"
	refuses(t, bad, func() { ReadMore("Text", 0, ui.NewSignal(false), ReadMoreOptions{}) })
	refuses(t, bad, func() { ReadMore("Text", 2, nil, ReadMoreOptions{}) })
}
