package typography

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBlockquote(t *testing.T) {
	quote := ui.NewSignal("Quoted words")
	tt := uitest.Open(t, func() { Blockquote(quote) }, 300, 200)
	r := uitest.Find(t, tt, "Quoted words")
	bar := func() int { return inked(tt, ui.Rect{W: 1, H: r.H}, ui.LightTheme().Accent) }
	start := bar()
	if start > int(r.H)/3 {
		t.Errorf("the bar starts %d of %v tall", start, r.H)
	}
	tt.Advance(20 * time.Millisecond)
	if n := bar(); n <= start || n >= int(r.H) {
		t.Errorf("the bar is %d of %v on its way, from %d", n, r.H, start)
	}
	uitest.Settles(t, tt, "Blockquote bar")
	if n := bar(); n < int(r.H) {
		t.Errorf("the bar is %d tall, want %v", n, r.H)
	}
	quote.Set("Other words")
	tt.Frame()
	uitest.Find(t, tt, "Other words")
}

func TestPullQuote(t *testing.T) {
	quote, author := ui.NewSignal("A quote"), ui.NewSignal("Its author")
	tt := uitest.Open(t, func() { PullQuote(quote, author) }, 300, 200)
	start := uitest.Find(t, tt, "A quote")
	uitest.Settles(t, tt, "PullQuote")
	rest := uitest.Find(t, tt, "A quote")
	if d := start.Y - rest.Y; d <= 4 || d > 8 {
		t.Errorf("rises %v, want just under 8", d)
	}
	if by := uitest.Find(t, tt, "Its author"); by.Y <= rest.Y || by.Center().X != 150 || rest.Center().X != 150 {
		t.Errorf("quote %v and author %v are not centered", rest, by)
	}
	quote.Set("Another")
	author.Set("Someone")
	tt.Frame()
	uitest.Find(t, tt, "Another")
	uitest.Find(t, tt, "Someone")
}

func TestHighlight(t *testing.T) {
	text, back := ui.NewSignal("mm"), ui.LightTheme().Background
	tt := uitest.Open(t, func() { Highlight(text) }, 300, 200)
	// Under the letters, in the marker's band.
	r := uitest.Find(t, tt, "mm")
	left, y := int(r.X)+1, int(r.Y+r.H)-2
	right := int(r.X+r.W) - 2
	middle := int(r.Center().X)
	if !near(tt.Image(), middle, y, back) {
		t.Error("marker showed before its sweep")
	}
	tt.Advance(40 * time.Millisecond)
	if near(tt.Image(), middle, y, back) || !near(tt.Image(), right, y, back) {
		t.Error("the marker does not sweep from the left")
	}
	uitest.Settles(t, tt, "Highlight sweep")
	if near(tt.Image(), left, y, back) || near(tt.Image(), right, y, back) {
		t.Error("marker never swept in")
	}
	text.Set("mmmm")
	tt.Frame()
	if near(tt.Image(), right+8, y, back) {
		t.Error("the marker does not follow a longer text")
	}
}

func TestMark(t *testing.T) {
	text, back := ui.NewSignal("match"), ui.LightTheme().Background
	tt := uitest.Open(t, func() { Mark(text) }, 300, 200)
	corner := ui.Rect{W: 2, H: 2}
	start := darkness(tt, corner)
	uitest.Settles(t, tt, "Mark fade")
	if rest := darkness(tt, corner); start >= rest/2 {
		t.Errorf("mark showed before its fade: %d at first, %d at rest", start, rest)
	}
	if near(tt.Image(), 1, 1, back) {
		t.Error("mark never faded in")
	}
	text.Set("other")
	tt.Frame()
	uitest.Find(t, tt, "other")
}

func TestAbbr(t *testing.T) {
	abbr, full := ui.NewSignal("API"), ui.NewSignal("Application Programming Interface")
	tt := uitest.Open(t, func() { Abbr(abbr, full) }, 400, 200)
	r := uitest.Find(t, tt, "API")
	dots := func() int { return darkness(tt, bottom(r)) }
	start := dots()
	uitest.Settles(t, tt, "Abbr dots")
	if rest := dots(); rest == 0 || start >= rest/2 {
		t.Errorf("the dots do not fade in: %d at first, %d at rest", start, rest)
	}
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if !tt.HasText("Application Programming Interface") {
		t.Error("full term tooltip missing")
	}
	full.Set("Another term")
	abbr.Set("AT")
	tt.Frame()
	if !tt.HasExactText("Another term") || !tt.HasExactText("AT") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTruncate(t *testing.T) {
	const long = "A long title that cannot fit on one line"
	text := ui.NewSignal(long)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(80)).Children(func() { Truncate(text) })
	}, 300, 200)
	r := uitest.Find(t, tt, long)
	if r.W > 80.5 || r.H > 30 {
		t.Errorf("truncated to %v x %v", r.W, r.H)
	}
	before := textCount(tt, long)
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if textCount(tt, long) <= before {
		t.Error("full text tooltip missing")
	}
	text.Set("Another title that cannot fit")
	tt.Frame()
	if textCount(tt, "Another title that cannot fit") != 2 {
		t.Errorf("texts %q", tt.Texts())
	}
}
