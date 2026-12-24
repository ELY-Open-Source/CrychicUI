package motion

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// texts makes items whose ID differs from their text.
func texts(names ...string) []Item {
	items := make([]Item, len(names))
	for i, n := range names {
		items[i] = Item{ID: "id-" + n, Text: n}
	}
	return items
}

func TestRings(t *testing.T) {
	tt := uitest.Open(t, padded(func() { Rings(RingsOptions{}).Label("rings") }), 200, 200)
	r := uitest.Find(t, tt, "rings")
	moves(t, tt, "rings", func() float32 { return float32(inked(tt, r)) })
	stillUnderReduceMotion(t, tt, "rings")
	panics(t, "motion: Rings needs a positive Count", func() { Rings(RingsOptions{Count: -1}) })
}

func TestMorph(t *testing.T) {
	open, changes := ui.NewSignal(false), 0
	tt := uitest.Open(t, padded(func() { Morph("Panel", open, func() { ui.Text("Inside") }).OnChange(func() { changes++ }) }), 400, 300)
	w0 := uitest.Find(t, tt, "Panel").W
	before := uitest.Baseline()
	uitest.Click(t, tt, "Panel")
	if !open.Peek() || changes != 1 {
		t.Fatalf("open %v, changes %d", open.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Swipe)
	uitest.Settles(t, tt, "grow")
	if w := uitest.Find(t, tt, "Panel").W; w <= 4*w0 || !tt.HasText("Inside") {
		t.Errorf("open: width %v from %v, texts %q", w, w0, tt.Texts())
	}
	uitest.Click(t, tt, "Panel")
	if open.Peek() || changes != 2 {
		t.Fatalf("second click: open %v, changes %d", open.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Swipe, sound.Swipe)
	uitest.Settles(t, tt, "shrink")
	if w := uitest.Find(t, tt, "Panel").W; w != w0 || tt.HasText("Inside") {
		t.Errorf("closed: width %v, texts %q", w, tt.Texts())
	}
	open.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "opened by the app")
	open.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "closed by the app")
	if w := uitest.Find(t, tt, "Panel").W; w != w0 || tt.HasText("Inside") || changes != 2 {
		t.Errorf("closed by the app: width %v, texts %q, changes %d", w, tt.Texts(), changes)
	}
	panics(t, "motion: Morph needs a label, an open pointer and content", func() { Morph("x", nil, dot) })
}

func TestSharedMove(t *testing.T) {
	open, changes := ui.NewSignal(""), 0
	detail := func(id string) { ui.Text("Details " + id) }
	tt := uitest.Open(t, func() {
		SharedMove(texts("Alpha", "Beta"), open, detail, SharedMoveOptions{}).OnChange(func() { changes++ })
	}, 400, 300)
	line := uitest.Find(t, tt, "Beta")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Beta")
	if open.Peek() != "id-Beta" || changes != 1 {
		t.Fatalf("open %q, changes %d", open.Peek(), changes)
	}
	tt.Advance(16 * time.Millisecond)
	flying := uitest.Find(t, tt, "Beta").Y
	tt.Advance(2 * time.Second)
	if rest := uitest.Find(t, tt, "Beta").Y; flying <= rest || !tt.HasText("Details id-Beta") {
		t.Errorf("did not fly from the row at %v: %v then %v", line.Y, flying, rest)
	}
	uitest.Click(t, tt, "Back")
	if open.Peek() != "" || changes != 2 {
		t.Fatalf("back left open %q, changes %d", open.Peek(), changes)
	}
	uitest.Cues(t, before, sound.Open, sound.Close)
	tt.Advance(2 * time.Second)
	open.Set("id-Alpha")
	tt.Frame()
	tt.Advance(2 * time.Second)
	if !tt.HasText("Details id-Alpha") || tt.HasText("Beta") || changes != 2 {
		t.Errorf("opened by the app: texts %q, changes %d", tt.Texts(), changes)
	}
	const want = "motion: SharedMove needs items, an open index from -1 and a detail"
	uitest.Panics(t, want, func() {
		open.Set("gone")
		tt.Frame()
	})
	none := ui.NewSignal("")
	panics(t, want, func() { SharedMove(texts("a"), ui.NewSignal("b"), detail, SharedMoveOptions{}) })
	panics(t, want, func() { SharedMove(texts(), none, detail, SharedMoveOptions{}) })
	panics(t, want, func() { SharedMove(texts("a"), nil, detail, SharedMoveOptions{}) })
	panics(t, "motion: SharedMove items need text", func() { SharedMove(texts(""), none, detail, SharedMoveOptions{}) })
	panics(t, "motion: SharedMove requires non-empty item ID", func() { SharedMove([]Item{{"", "a"}}, none, detail, SharedMoveOptions{}) })
}

func TestShuffle(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e"}
	items, changes := ui.NewSignalFunc(texts(names...), nil), 0
	tt := uitest.Open(t, func() { Shuffle(items, ShuffleOptions{}).OnChange(func() { changes++ }) }, 300, 400)
	ys := func() []float32 {
		var out []float32
		for _, n := range names {
			out = append(out, uitest.Find(t, tt, n).Y)
		}
		return out
	}
	start := ys()
	before := uitest.Baseline()
	uitest.Click(t, tt, "Shuffle")
	uitest.Cues(t, before, sound.Swipe)
	uitest.Settles(t, tt, "rows slide")
	if slices.Equal(start, ys()) || changes != 1 {
		t.Errorf("order did not change, or changes %d", changes)
	}
	names = append(names, "f")
	items.Set(texts(names...))
	tt.Frame()
	tt.Advance(2 * time.Second)
	if now := ys(); !slices.IsSorted(now) {
		t.Errorf("a longer list keeps an old order: %v", now)
	}
	items.Set(nil)
	tt.Frame()
	uitest.Click(t, tt, "Shuffle")
	const want = "motion: Shuffle items need distinct text"
	uitest.Panics(t, want, func() {
		items.Set([]Item{{"1", "a"}, {"2", "a"}})
		tt.Frame()
	})
	panics(t, want, func() { Shuffle([]Item{{"1", "a"}, {"2", "a"}}, ShuffleOptions{}) })
	panics(t, "motion: Shuffle needs items", func() { Shuffle([]Item{}, ShuffleOptions{}) })
	panics(t, "motion: Shuffle duplicate key 1 (keys must be unique)", func() { Shuffle([]Item{{"1", "a"}, {"1", "b"}}, ShuffleOptions{}) })
}

func TestShuffleFadesToANewTheme(t *testing.T) {
	tt := uitest.Open(t, func() { Shuffle(texts("a"), ShuffleOptions{}) }, 300, 200)
	r := uitest.Find(t, tt, "a")
	x, y := int(r.X)-4, int(r.Center().Y)
	if !tinted(tt, x, y, ui.LightTheme().Surface) {
		t.Fatal("not on the chip")
	}
	tt.SetDark(true)
	if tinted(tt, x, y, ui.DarkTheme().Surface) {
		t.Error("the chip took the dark surface at once")
	}
	uitest.Settles(t, tt, "theme fade")
	if !tinted(tt, x, y, ui.DarkTheme().Surface) {
		t.Error("the chip never took the dark surface")
	}
}

func TestArriveList(t *testing.T) {
	items := ui.NewSignalFunc(texts("b", "c"), nil)
	before := uitest.Baseline()
	tt := uitest.Open(t, func() { ArriveList(items) }, 300, 300)
	uitest.Cues(t, before)
	y0 := uitest.Find(t, tt, "b").Y
	items.Set(texts("a", "b", "c"))
	tt.Frame()
	uitest.Cues(t, before, sound.Notify)
	if a := uitest.Find(t, tt, "a").Y; a >= y0 {
		t.Errorf("a starts at %v, want above %v", a, y0)
	}
	uitest.Settles(t, tt, "arrival")
	if y := uitest.Find(t, tt, "b").Y; y <= y0 {
		t.Errorf("b did not move down: %v to %v", y0, y)
	}
	items.Set([]Item{{"id-a", "renamed"}, {"id-b", "b"}, {"id-c", "c"}})
	tt.Frame()
	uitest.Find(t, tt, "renamed")
	uitest.Cues(t, before, sound.Notify)
	if inMotion(tt) {
		t.Error("a new text made its item arrive again")
	}
	items.Set(texts("b", "c"))
	tt.Frame()
	uitest.Settles(t, tt, "leaving")
	if y := uitest.Find(t, tt, "b").Y; y != y0 || tt.HasText("renamed") {
		t.Errorf("b at %v, want %v; texts %q", y, y0, tt.Texts())
	}
	uitest.Panics(t, "motion: ArriveList items need distinct text", func() {
		items.Set([]Item{{"1", "a"}, {"2", "a"}})
		tt.Frame()
	})
	panics(t, "motion: ArriveList duplicate key 1 (keys must be unique)", func() { ArriveList([]Item{{"1", "a"}, {"1", "b"}}) })
}

func TestPresence(t *testing.T) {
	shown := ui.NewSignal(true)
	tt := uitest.Open(t, padded(func() { Presence(shown, func() { ui.Text("Hi") }) }), 200, 200)
	uitest.Find(t, tt, "Hi")
	shown.Set(false)
	tt.Frame()
	uitest.Settles(t, tt, "exit")
	if tt.HasText("Hi") {
		t.Error("still shown")
	}
	shown.Set(true)
	tt.Frame()
	uitest.Settles(t, tt, "enter")
	uitest.Find(t, tt, "Hi")
	panics(t, "motion: Presence needs content", func() { Presence(true, nil) })
	var none func() bool
	panics(t, "motion: Presence requires non-nil shown", func() { Presence(none, dot) })
}

func TestExpand(t *testing.T) {
	n := ui.NewSignal(1)
	tt := uitest.Open(t, func() {
		Expand(func() {
			ui.For(func() []int { return identity(n.Get()) }, same[int], func(i int) { ui.Textf("Line %d", i) })
		}).Label("box")
	}, 300, 300)
	h1 := uitest.Find(t, tt, "box").H
	n.Set(4)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	mid := uitest.Find(t, tt, "box").H
	uitest.Settles(t, tt, "grow")
	if h := uitest.Find(t, tt, "box").H; !(h1 < mid && mid < h) {
		t.Errorf("heights %v, %v, %v", h1, mid, h)
	}
	panics(t, "motion: Expand needs content", func() { Expand(nil) })
}

func TestCrossFade(t *testing.T) {
	b := ui.NewSignal(false)
	tt := uitest.Open(t, padded(func() { CrossFade(b, dot, func() { ui.Text("Second") }) }), 200, 200)
	th := ui.LightTheme()
	r := uitest.Find(t, tt, "dot")
	x, y := int(r.X+20), int(r.Y+20)
	b.Set(true)
	tt.Frame()
	tt.Advance(60 * time.Millisecond)
	if tinted(tt, x, y, th.Accent) || tinted(tt, x, y, th.Background) {
		t.Errorf("mid fade pixel %v is not between", tt.Image().RGBAAt(x, y))
	}
	uitest.Settles(t, tt, "fade")
	if tt.HasText("dot") || !tt.HasText("Second") {
		t.Errorf("after fade %q", tt.Texts())
	}
	panics(t, "motion: CrossFade needs two contents", func() { CrossFade(b, dot, nil) })
	var none func() bool
	panics(t, "motion: CrossFade requires non-nil showB", func() { CrossFade(none, dot, dot) })
}
