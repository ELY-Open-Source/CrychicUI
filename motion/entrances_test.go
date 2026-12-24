package motion

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestFadeIn(t *testing.T) {
	run := ui.NewSignal[uint64](0)
	tt := uitest.Open(t, func() { FadeIn(run.Get, dot) }, 200, 100)
	accent := ui.LightTheme().Accent
	r := uitest.Find(t, tt, "dot")
	cx, cy := int(r.X+20), int(r.Y+20)
	if tinted(tt, cx, cy, accent) {
		t.Error("starts opaque")
	}
	uitest.Settles(t, tt, "fade")
	if !tinted(tt, cx, cy, accent) {
		t.Error("never opaque")
	}
	run.Set(1)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	if tinted(tt, cx, cy, accent) {
		t.Error("run change did not replay")
	}
	uitest.Settles(t, tt, "replay")
	if !tinted(tt, cx, cy, accent) {
		t.Error("replay never opaque")
	}
	panics(t, "motion: FadeIn needs content", func() { FadeIn(never, nil) })
	panics(t, "motion: FadeIn requires non-nil run", func() { FadeIn(nil, dot) })
}

func TestSlideIn(t *testing.T) {
	side := ui.NewSignal(Bottom)
	tt := uitest.Open(t, padded(func() {
		ui.DynamicOn(side.Get, func(from Side) { SlideIn(SlideInOptions{From: from}, dot) })
	}), 200, 200)
	y0 := uitest.Find(t, tt, "dot").Y
	uitest.Settles(t, tt, "slide")
	// 16 ms in, 24 DIP less 22 %.
	if y1 := uitest.Find(t, tt, "dot").Y; abs(y0-y1-18.7) > 0.1 {
		t.Errorf("from bottom: %v to %v", y0, y1)
	}
	tt.SetDirection(ui.RightToLeft)
	side.Set(Start)
	tt.Frame()
	x0 := uitest.Find(t, tt, "dot").X
	uitest.Settles(t, tt, "slide start")
	if x1 := uitest.Find(t, tt, "dot").X; abs(x0-x1-18.7) > 0.1 {
		t.Errorf("rtl start should come from the right: %v to %v", x0, x1)
	}
	panics(t, "motion: SlideIn has an unknown side", func() { SlideIn(SlideInOptions{From: 9}, dot) })
	panics(t, "motion: SlideIn needs content", func() { SlideIn(SlideInOptions{}, nil) })
}

func TestScaleIn(t *testing.T) {
	tt := uitest.Open(t, func() { ScaleIn(dot) }, 200, 100)
	if w := uitest.Find(t, tt, "dot").W; w > 37 {
		t.Errorf("starts at %v wide, want 36", w)
	}
	uitest.Settles(t, tt, "scale")
	if w := uitest.Find(t, tt, "dot").W; w != 40 {
		t.Errorf("rests at %v wide", w)
	}
	panics(t, "motion: ScaleIn needs content", func() { ScaleIn(nil) })
}

func TestBlurIn(t *testing.T) {
	tt := uitest.Open(t, padded(func() { BlurIn(dot) }), 200, 200)
	bg := ui.LightTheme().Background
	r := uitest.Find(t, tt, "dot")
	x, y := int(r.X)-3, int(r.Y+20)
	if tinted(tt, x, y, bg) {
		t.Error("edge starts sharp")
	}
	uitest.Settles(t, tt, "blur")
	if !tinted(tt, x, y, bg) {
		t.Error("edge never sharpens")
	}
	panics(t, "motion: BlurIn needs content", func() { BlurIn(nil) })
}

func TestFlipIn(t *testing.T) {
	tt := uitest.Open(t, padded(func() { FlipIn(dot) }), 200, 200)
	// 16 ms in, turned by 70 degrees.
	if h := uitest.Find(t, tt, "dot").H; h > 40*0.345 {
		t.Errorf("starts %v tall, want nearly edge-on", h)
	}
	uitest.Settles(t, tt, "flip")
	if h := uitest.Find(t, tt, "dot").H; h != 40 {
		t.Errorf("rests %v tall", h)
	}
	panics(t, "motion: FlipIn needs content", func() { FlipIn(nil) })
}

func TestStagger(t *testing.T) {
	text := func(it Item) { ui.Text(it.Text) }
	three := []Item{{"a", "Item 0"}, {"b", "Item 1"}, {"c", "Item 2"}}
	items := ui.NewSignalFunc(three, nil)
	tt := uitest.Open(t, func() { Stagger(items, itemID, text, StaggerOptions{}) }, 300, 300)
	tt.Advance(2 * time.Second)
	rest := []float32{uitest.Find(t, tt, "Item 0").Y, uitest.Find(t, tt, "Item 2").Y}
	early := uitest.Open(t, func() { Stagger(three, itemID, text, StaggerOptions{}) }, 300, 300)
	early.Advance(120 * time.Millisecond)
	if d0, d2 := uitest.Find(t, early, "Item 0").Y-rest[0], uitest.Find(t, early, "Item 2").Y-rest[1]; d0 >= d2 {
		t.Errorf("item 0 off by %v, item 2 by %v: no stagger", d0, d2)
	}
	items.Set(append(three[:3:3], Item{"d", "Item 3"}))
	tt.Frame()
	if !inMotion(tt) {
		t.Error("an item added later did not arrive")
	}
	tt.Advance(250 * time.Millisecond)
	if inMotion(tt) {
		t.Error("an item added later waited for its index")
	}
	items.Set([]Item{{"a", "Renamed"}, three[1]})
	tt.Frame()
	uitest.Find(t, tt, "Renamed")
	if inMotion(tt) {
		t.Error("a new text made its item arrive again")
	}
	const want = "motion: Stagger needs n ≥ 0, an item and a positive Step"
	panics(t, want, func() { Stagger(three, itemID, nil, StaggerOptions{}) })
	panics(t, want, func() { Stagger(three, itemID, text, StaggerOptions{Step: -1}) })
	panics(t, "motion: Stagger requires non-nil key", func() { Stagger[Item, string](three, nil, text, StaggerOptions{}) })
	uitest.Panics(t, "motion: Stagger duplicate key a (keys must be unique)", func() {
		items.Set([]Item{{"a", "1"}, {"a", "2"}})
		tt.Frame()
	})
}
