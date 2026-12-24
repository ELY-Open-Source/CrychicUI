package motion

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// scrolled is a 100 DIP window onto n lines.
func scrolled(st *ui.ScrollState, n *ui.Signal[int]) {
	ui.ScrollView().TrackScroll(st).Style(s.Height(100)).Children(func() {
		ui.For(func() []int { return identity(n.Get()) }, same[int], func(i int) {
			ui.Box().Style(s.Height(20)).Children(func() { ui.Textf("Line %d", i) })
		})
	})
}

func TestScrollProgress(t *testing.T) {
	st, n := ui.NewScrollState(), ui.NewSignal(20)
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st).Style(s.Width(200))
		scrolled(st, n)
	}, 200, 140)
	accent := ui.LightTheme().Accent
	tt.Frame()
	st.ScrollTo(0, st.MaxY()/2)
	tt.Frame()
	uitest.Settles(t, tt, "bar")
	if !tinted(tt, 90, 1, accent) || tinted(tt, 110, 1, accent) {
		t.Error("bar does not end at half")
	}
	st.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	tt.Advance(time.Second)
	if !tinted(tt, 198, 1, accent) {
		t.Error("bar not full at the end")
	}
	const want = "motion: ScrollProgress needs a label and a scroll state"
	panics(t, want, func() { ScrollProgress("", st) })
	panics(t, want, func() { ScrollProgress("x", nil) })
}

func TestScrollProgressFollowsTheWheel(t *testing.T) {
	st, n := ui.NewScrollState(), ui.NewSignal(20)
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st).Style(s.Width(200))
		scrolled(st, n)
	}, 200, 140)
	tt.Scroll(at(100, 60), 0, 150)
	tt.Advance(time.Second)
	if st.Y() <= 0 || !tinted(tt, 5, 1, ui.LightTheme().Accent) {
		t.Errorf("wheel scroll: Y %v, bar empty", st.Y())
	}
}

func TestScrollProgressFollowsContent(t *testing.T) {
	st, n := ui.NewScrollState(), ui.NewSignal(20)
	tt := uitest.Open(t, func() {
		ScrollProgress("Read", st).Style(s.Width(200))
		scrolled(st, n)
	}, 200, 140)
	tt.Scroll(at(100, 60), 0, 100)
	tt.Advance(time.Second)
	half := st.Y() / st.MaxY()
	n.Set(80)
	tt.Frame()
	tt.Advance(time.Second)
	want := st.Y() / st.MaxY()
	x := int(200 * (half + want) / 2)
	if want >= half || tinted(tt, x, 1, ui.LightTheme().Accent) {
		t.Errorf("bar kept %v of the old content; want %v", half, want)
	}
}

func TestScrollFade(t *testing.T) {
	st, n := ui.NewScrollState(), ui.NewSignal(40)
	tt := uitest.Open(t, func() {
		ScrollFade(st, ScrollFadeOptions{}, dot)
		scrolled(st, n)
	}, 200, 200)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "dot")
	x, y := int(r.X+20), int(r.Y+10)
	if !tinted(tt, x, y, th.Accent) {
		t.Error("not opaque at the top")
	}
	// The state tells of a scroll one frame late.
	st.ScrollTo(0, 40)
	tt.Frame()
	tt.Frame()
	if tinted(tt, x, y, th.Accent) || tinted(tt, x, y, th.Background) {
		t.Error("not half gone at half the distance")
	}
	st.ScrollTo(0, 80)
	tt.Frame()
	tt.Frame()
	if !tinted(tt, x, y, th.Background) {
		t.Error("not gone after the distance")
	}
	panics(t, "motion: ScrollFade needs a scroll state and content", func() { ScrollFade(nil, ScrollFadeOptions{}, dot) })
	panics(t, "motion: ScrollFade needs a positive Distance", func() { ScrollFade(st, ScrollFadeOptions{Distance: -1}, dot) })
}

func TestScrollReveal(t *testing.T) {
	st := ui.NewScrollState()
	names := make([]string, 10)
	for i := range names {
		names[i] = "Row " + strconv.Itoa(i)
	}
	bar := func(name string) { ui.Box().Style(s.Size(100, 30), s.Background(s.Palette.Accent)).Label(name) }
	tt := uitest.Open(t, func() {
		ui.ScrollView().TrackScroll(st).Style(s.Height(120)).Children(func() { ScrollReveal(names, same[string], bar) })
	}, 200, 120)
	shown := func(name string) bool {
		c := uitest.Find(t, tt, name).Center()
		return tinted(tt, int(c.X), int(c.Y), ui.LightTheme().Accent)
	}
	uitest.Settles(t, tt, "first rows")
	if !shown("Row 0") {
		t.Error("row in view not revealed")
	}
	st.ScrollTo(0, math.MaxFloat32)
	tt.Frame()
	tt.Frame()
	if shown("Row 9") {
		t.Error("row 9 shown before it arrived")
	}
	uitest.Settles(t, tt, "row 9")
	if !shown("Row 9") {
		t.Error("row 9 never revealed")
	}
	panics(t, "motion: ScrollReveal needs n ≥ 0 and a row", func() { ScrollReveal(names, same[string], nil) })
	panics(t, "motion: ScrollReveal duplicate key a (keys must be unique)", func() { ScrollReveal([]string{"a", "a"}, same[string], bar) })
}

func TestSequence(t *testing.T) {
	run, clicked := ui.NewSignal[uint64](0), 0
	tt := uitest.Open(t, padded(func() {
		Sequence(run.Get, "Welcome", "Three steps to start.", SequenceOptions{OnAction: func() { clicked++ }})
	}), 400, 300)
	title, act := uitest.Find(t, tt, "Welcome").Y, uitest.Find(t, tt, "Continue").Y
	tt.Advance(200 * time.Millisecond)
	if dt, da := title-uitest.Find(t, tt, "Welcome").Y, act-uitest.Find(t, tt, "Continue").Y; dt <= da {
		t.Errorf("title moved %v, action %v: not in order", dt, da)
	}
	uitest.Settles(t, tt, "sequence")
	rest := uitest.Find(t, tt, "Welcome").Y
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if uitest.Find(t, tt, "Welcome").Y <= rest {
		t.Error("run change did not replay")
	}
	tt.Advance(2 * time.Second)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Continue")
	if clicked != 1 {
		t.Errorf("clicked %d", clicked)
	}
	uitest.Cues(t, before, sound.Tap)
	panics(t, "motion: Sequence needs a title and a body", func() { Sequence(never, "x", "", SequenceOptions{}) })
	panics(t, "motion: Sequence requires non-nil run", func() { Sequence(nil, "x", "y", SequenceOptions{}) })
}

func TestKeyPath(t *testing.T) {
	tt := uitest.Open(t, padded(func() { KeyPath() }), 300, 200)
	accent := ui.LightTheme().Accent
	moves(t, tt, "key path", func() float32 { x, y := middle(tt, accent); return x + 1000*y })
	stillUnderReduceMotion(t, tt, "key path")
}

func TestArcCounter(t *testing.T) {
	v := ui.NewSignal(75.0)
	tt := uitest.Open(t, padded(func() { ArcCounter("Score", v, 100, ArcCounterOptions{}) }), 300, 300)
	r := uitest.Find(t, tt, "Score")
	arc := func() int { return pixels(tt, r, ui.LightTheme().Accent) }
	number := func() float64 {
		for _, text := range tt.Texts() {
			if n, err := strconv.ParseFloat(text, 64); err == nil {
				return n
			}
		}
		t.Fatalf("no number in %q", tt.Texts())
		return 0
	}
	// The first frame comes 16 ms in, at 5.9 %.
	first := arc()
	if number() != 4 {
		t.Errorf("starts with number %v, want 4", number())
	}
	tt.Advance(200 * time.Millisecond)
	mid, n := arc(), number()
	uitest.Settles(t, tt, "arc")
	full := arc()
	if !(10*first < full && first < mid && mid < full) || !(0 < n && n < 75) || number() != 75 {
		t.Errorf("arc %d then %d, number %v then %v", mid, full, n, number())
	}
	v.Set(25)
	tt.Frame()
	uitest.Settles(t, tt, "arc back")
	if arc() >= full || number() != 25 {
		t.Errorf("after 25: arc %d of %d, number %v", arc(), full, number())
	}
	part := ui.NewSignal(0.0)
	same := uitest.Open(t, padded(func() { ArcCounter("Part", part, 1, ArcCounterOptions{}) }), 300, 300)
	part.Set(0.4)
	same.Frame()
	uitest.Settles(t, same, "arc under the same number")
	if n := pixels(same, uitest.Find(t, same, "Part"), ui.LightTheme().Accent); n == 0 || !same.HasText("0") {
		t.Errorf("arc under the same number: %d pixels, texts %q", n, same.Texts())
	}
	const want = "motion: ArcCounter needs a label and 0 ≤ value ≤ total"
	uitest.Panics(t, want, func() {
		v.Set(101)
		tt.Frame()
	})
	panics(t, want, func() { ArcCounter("x", 2, 1, ArcCounterOptions{}) })
	panics(t, want, func() { ArcCounter("", 0, 1, ArcCounterOptions{}) })
	panics(t, "motion: ArcCounter needs finite numbers", func() { ArcCounter("x", 0, nan(), ArcCounterOptions{}) })
}
