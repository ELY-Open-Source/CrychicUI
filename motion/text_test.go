package motion

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTypewriter(t *testing.T) {
	text := ui.NewSignal("Hi there you")
	before := uitest.Baseline()
	tt := uitest.Open(t, func() { Typewriter(text, TypewriterOptions{}) }, 300, 80)
	tt.Advance(160 * time.Millisecond)
	part := uitest.Find(t, tt, "Hi there you").W
	tt.Advance(time.Second)
	full := uitest.Find(t, tt, "Hi there you").W
	if part <= 0 || part >= full/2 {
		t.Errorf("typed widths %v then %v", part, full)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	text.Set("New")
	tt.Frame()
	if w := uitest.Find(t, tt, "New").W; w > 0 {
		t.Errorf("new text did not restart: %v wide", w)
	}
	loops(t, tt, "caret")
	if uitest.Find(t, tt, "New").W == 0 {
		t.Error("new text never typed")
	}
	text.Set("")
	tt.Frame()
	loops(t, tt, "caret after no text")
	before = uitest.Baseline()
	burst := uitest.Open(t, func() { Typewriter("a b c d", TypewriterOptions{Every: time.Millisecond}) }, 300, 80)
	burst.Advance(20 * time.Millisecond)
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	const want = "motion: Typewriter needs text and a positive Every"
	panics(t, want, func() { Typewriter("", TypewriterOptions{}) })
	panics(t, want, func() { Typewriter("x", TypewriterOptions{Every: -1}) })
}

func TestScramble(t *testing.T) {
	text := ui.NewSignal("CRYCHIC")
	tt := uitest.Open(t, func() { Scramble(text, ScrambleOptions{}) }, 300, 80)
	if looks(tt, "CRYCHIC") {
		t.Error("starts settled")
	}
	uitest.Settles(t, tt, "scramble")
	if !looks(tt, "CRYCHIC") {
		t.Error("never settled")
	}
	text.Set("OTHER")
	tt.Frame()
	if looks(tt, "OTHER") {
		t.Error("new text starts settled")
	}
	uitest.Settles(t, tt, "new text")
	if !looks(tt, "OTHER") {
		t.Error("new text never settled")
	}
	hashes := uitest.Open(t, func() { Scramble("AB C", ScrambleOptions{Glyphs: "#"}) }, 300, 80)
	if !looks(hashes, "## #") {
		t.Error("custom glyphs not drawn")
	}
	panics(t, "motion: Scramble needs text", func() { Scramble("", ScrambleOptions{}) })
}

func TestWordRotate(t *testing.T) {
	turns, shown := 0, ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Show(shown, func() {
			WordRotate([]string{"fast", "calm"}, WordRotateOptions{Every: time.Second}).OnChange(func() { turns++ })
		})
	}, 300, 80)
	uitest.Find(t, tt, "fast")
	tt.Advance(1100 * time.Millisecond)
	uitest.Find(t, tt, "calm")
	tt.Advance(time.Second)
	uitest.Find(t, tt, "fast")
	if turns != 2 || tt.Timers() != 1 {
		t.Errorf("turns %d, timers %d", turns, tt.Timers())
	}
	shown.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if turns != 2 || tt.Timers() != 0 {
		t.Errorf("gone, it still turned: turns %d, timers %d", turns, tt.Timers())
	}
	panics(t, "motion: WordRotate words need text", func() { WordRotate([]string{""}, WordRotateOptions{}) })
	panics(t, "motion: WordRotate needs words and a positive Every", func() { WordRotate(nil, WordRotateOptions{}) })
}

func TestWordFade(t *testing.T) {
	text := ui.NewSignal("one two three")
	tt := uitest.Open(t, func() { WordFade(text) }, 300, 80)
	y0 := uitest.Find(t, tt, "three").Y
	uitest.Settles(t, tt, "words")
	if y1 := uitest.Find(t, tt, "three").Y; y0 <= y1 {
		t.Errorf("last word did not rise: %v to %v", y0, y1)
	}
	text.Set("four")
	tt.Frame()
	uitest.Find(t, tt, "four")
	uitest.Settles(t, tt, "new words")
	panics(t, "motion: WordFade needs words", func() { WordFade("  ") })
	panics(t, "motion: WordFade needs words", func() { WordFade("") })
}

func TestLetterPull(t *testing.T) {
	text := ui.NewSignal("Crychic")
	tt := uitest.Open(t, padded(func() { LetterPull(text) }), 300, 160)
	r := uitest.Find(t, tt, "Crychic")
	// 16 ms in, only C has begun.
	rest := func(r ui.Rect) ui.Rect { return ui.Rect{X: r.X + 18, Y: r.Y, W: r.W - 18, H: r.H} }
	if n := inked(tt, rest(r)); n != 0 {
		t.Errorf("starts with %d pixels inked", n)
	}
	uitest.Settles(t, tt, "letters")
	if n := inked(tt, r); n < 50 {
		t.Errorf("letters never landed: %d pixels", n)
	}
	text.Set("Ave Mujica")
	tt.Frame()
	if n := inked(tt, rest(uitest.Find(t, tt, "Ave Mujica"))); n != 0 {
		t.Errorf("new text starts with %d pixels inked", n)
	}
	uitest.Settles(t, tt, "new letters")
	panics(t, "motion: LetterPull needs text", func() { LetterPull("") })
}

func TestWaveText(t *testing.T) {
	text := ui.NewSignal("Wave")
	tt := uitest.Open(t, func() { WaveText(text) }, 300, 80)
	r := uitest.Find(t, tt, "Wave")
	a := inkRows(tt, r)
	tt.Advance(300 * time.Millisecond)
	if slices.Equal(a, inkRows(tt, r)) {
		t.Error("letters did not move")
	}
	loops(t, tt, "wave")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if inMotion(tt) {
		t.Error("reduced motion still waves")
	}
	text.Set("Longer wave")
	tt.Frame()
	if w := uitest.Find(t, tt, "Longer wave").W; w <= r.W {
		t.Errorf("longer text %v wide, shorter %v", w, r.W)
	}
	fixed := uitest.Open(t, func() { WaveText(text).Style(s.Size(200, 40)) }, 300, 80)
	fixed.SetPreferences(ui.Preferences{ReduceMotion: true})
	fixed.Frame()
	whole := ui.Rect{W: 300, H: 80}
	long := inkRows(fixed, whole)
	text.Set("Short")
	fixed.Frame()
	if slices.Equal(long, inkRows(fixed, whole)) {
		t.Error("new text of the same size keeps the old picture")
	}
	panics(t, "motion: WaveText needs text", func() { WaveText("") })
}

func TestNumberTicker(t *testing.T) {
	v := ui.NewSignal(1000.0)
	tt := uitest.Open(t, func() { NumberTicker(v, NumberTickerOptions{}) }, 300, 80)
	// The first frame comes 16 ms in, at 5.9 %.
	if !looks(tt, "59", "tnum") {
		t.Errorf("does not start near 0: %q", tt.Texts())
	}
	tt.Advance(300 * time.Millisecond)
	if looks(tt, "0", "tnum") || looks(tt, "1000", "tnum") {
		t.Error("no count between 0 and 1000")
	}
	tt.Advance(time.Second)
	if !looks(tt, "1000", "tnum") {
		t.Error("does not end at 1000")
	}
	v.Set(500)
	tt.Frame()
	uitest.Find(t, tt, "500")
	tt.Advance(100 * time.Millisecond)
	if looks(tt, "500", "tnum") || looks(tt, "1000", "tnum") {
		t.Error("no count between 1000 and 500")
	}
	uitest.Settles(t, tt, "count down")
	if !looks(tt, "500", "tnum") {
		t.Error("does not end at 500")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Set(7)
	tt.Frame()
	if !looks(tt, "7", "tnum") {
		t.Error("less motion does not show the number at once")
	}
	rest := uitest.Open(t, func() { NumberTicker(2.5, NumberTickerOptions{From: 2.5, Format: "%.1f"}) }, 300, 80)
	if !looks(rest, "2.5", "tnum") || inMotion(rest) {
		t.Error("format or from ignored")
	}
	const want = "motion: NumberTicker needs finite numbers"
	uitest.Panics(t, want, func() {
		v.Set(nan())
		tt.Frame()
	})
	panics(t, want, func() { NumberTicker(nan(), NumberTickerOptions{}) })
	panics(t, want, func() { NumberTicker(1, NumberTickerOptions{From: nan()}) })
	var none func() float64
	panics(t, "motion: NumberTicker requires non-nil value", func() { NumberTicker(none, NumberTickerOptions{}) })
}

func TestRollingDigits(t *testing.T) {
	v := ui.NewSignal[int64](41)
	tt := uitest.Open(t, func() { RollingDigits(v.Get) }, 300, 80)
	uitest.Find(t, tt, "41")
	v.Set(42)
	tt.Frame()
	uitest.Settles(t, tt, "roll")
	uitest.Find(t, tt, "42")
	size := func(view func()) ui.Rect { return uitest.Find(t, uitest.Open(t, view, 300, 80), "41") }
	small := size(func() { RollingDigits(func() int64 { return 41 }).Style(s.FontSize(12)) })
	plain := size(func() { ui.Text("41").Style(s.FontSize(12), s.FontWeight(s.Bold), s.FontFeatures("tnum")) })
	if small.W != plain.W || small.H != plain.H {
		t.Errorf("a caller's font size: %v, want the bold %v", small, plain)
	}
	panics(t, "motion: RollingDigits requires non-nil value", func() { RollingDigits(nil) })
}
