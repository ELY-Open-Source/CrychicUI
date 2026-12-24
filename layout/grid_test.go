package layout

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func two() int { return 2 }

// block is a column h high that shows its name.
func block(name string, h func() float32) { ui.Column().Style(s.Height(h)).Children(text(name)) }

func TestMasonryFillsShortest(t *testing.T) {
	tt := uitest.Open(t, func() {
		Masonry(two, []string{"I0", "I1", "I2", "I3"}, same[string], func(v string) {
			block(v, func() float32 {
				if v == "I0" {
					return 120
				}
				return 20
			})
		})
	}, 400, 400)
	tt.Advance(time2s)
	i0, i1, i2, i3 := uitest.Find(t, tt, "I0"), uitest.Find(t, tt, "I1"), uitest.Find(t, tt, "I2"), uitest.Find(t, tt, "I3")
	if i1.X == i0.X || i2.X != i1.X || i3.X != i1.X || !(i1.Y < i2.Y && i2.Y < i3.Y) {
		t.Errorf("placement %v %v %v %v", i0, i1, i2, i3)
	}
	rejects(t, "layout: Masonry needs a column", func() { Masonry(func() int { return 0 }, []string{}, same[string], label) })
}

func TestAutoGridColumns(t *testing.T) {
	tt := uitest.Open(t, func() {
		AutoGrid(120, []string{"G0", "G1", "G2", "G3"}, same[string], func(v string) { block(v, func() float32 { return 30 }) })
	}, 412, 300)
	tt.Advance(time2s)
	g0, g1, g2, g3 := uitest.Find(t, tt, "G0"), uitest.Find(t, tt, "G1"), uitest.Find(t, tt, "G2"), uitest.Find(t, tt, "G3")
	if !(g0.X < g1.X && g1.X < g2.X) || g0.Y != g2.Y || g3.X != g0.X || g3.Y <= g0.Y {
		t.Errorf("not 3 columns: %v %v %v %v", g0, g1, g2, g3)
	}
	tt.Resize(260, 300)
	tt.Advance(time2s)
	g0, g1, g2 = uitest.Find(t, tt, "G0"), uitest.Find(t, tt, "G1"), uitest.Find(t, tt, "G2")
	if g2.X != g0.X || g1.Y != g0.Y {
		t.Error("not 2 columns after resize")
	}
	rejects(t, "layout: AutoGrid minWidth must be finite and positive", func() { AutoGrid(0, []string{}, same[string], label) })
}

func TestBentoSpans(t *testing.T) {
	tt := uitest.Open(t, func() {
		Bento(3, []BentoTile{
			{ID: "wide", Cols: 2, Content: text("Wide")},
			{ID: "one", Content: text("One")},
			{ID: "two", Content: text("Two")},
		})
	}, 600, 300)
	w, one, two := uitest.Find(t, tt, "Wide"), uitest.Find(t, tt, "One"), uitest.Find(t, tt, "Two")
	if one.Y != w.Y || one.X < 380 || two.Y <= w.Y || two.X > w.X+1 {
		t.Errorf("spans wrong: %v %v %v", w, one, two)
	}
	uitest.Rests(t, tt, "Bento")
	tt.MoveTo(at(500, 40))
	uitest.Settles(t, tt, "Bento lift")
	rejects(t, "layout: Bento tile span out of range", func() { Bento(3, []BentoTile{{ID: "a", Cols: 4, Content: none}}) })
	rejects(t, "layout: Bento needs a column", func() { Bento(0, nil) })
}

func TestClusterAligns(t *testing.T) {
	align := ui.NewSignal(s.End)
	tt := uitest.Open(t, func() { Cluster(align, []string{"Tail"}, same[string], label) }, 300, 100)
	if r := uitest.Find(t, tt, "Tail"); abs(r.X+r.W-300) > 1 {
		t.Errorf("Tail ends at %v", r.X+r.W)
	}
	uitest.Rests(t, tt, "Cluster")
	align.Set(s.Start)
	tt.Frame()
	uitest.Settles(t, tt, "Cluster glide")
	if r := uitest.Find(t, tt, "Tail"); abs(r.X) > 1 {
		t.Errorf("Tail starts at %v", r.X)
	}
	rejects(t, "layout: Cluster align must be Start, Center or End", func() {
		Cluster(s.Stretch, []string{}, same[string], label)
	})
}

func TestColumnsEqual(t *testing.T) {
	items := ui.NewSignalFunc([]string{"C0", "C1"}, slices.Equal)
	tt := uitest.Open(t, func() { Columns(items, same[string], label) }, 400, 100)
	if x := uitest.Find(t, tt, "C1").X; abs(x-208) > 0.5 {
		t.Errorf("C1 at %v", x)
	}
	uitest.Rests(t, tt, "Columns")
	items.Set([]string{"C0", "C1", "C2"})
	tt.Frame()
	uitest.Settles(t, tt, "Columns width")
	if x := uitest.Find(t, tt, "C1").X; abs(x-(400-32)/3.0-16) > 0.5 {
		t.Errorf("C1 at %v after a third column", x)
	}
	rejects(t, "layout: Columns needs an item", func() { Columns([]string{}, same[string], label) })
}

// tall is a Masonry of three whose first height follows.
func tall(h0 *ui.Signal[float32]) {
	Masonry(two, []string{"I0", "I1", "I2"}, same[string], func(v string) {
		block(v, func() float32 {
			if v == "I0" {
				return h0.Get()
			}
			return 20
		})
	})
}

func TestMasonryReplacesWhenAnItemShrinks(t *testing.T) {
	h0 := ui.NewSignal[float32](120)
	tt := uitest.Open(t, func() { tall(h0) }, 400, 400)
	tt.Advance(time2s)
	x2 := uitest.Find(t, tt, "I2").X
	if x2 == uitest.Find(t, tt, "I0").X {
		t.Fatal("I2 starts under I0")
	}
	h0.Set(10)
	tt.Frame()
	if uitest.Find(t, tt, "I2").X != x2 {
		t.Error("I2 jumped instead of sliding")
	}
	uitest.Settles(t, tt, "Masonry slide")
	if uitest.Find(t, tt, "I2").X != uitest.Find(t, tt, "I0").X {
		t.Error("I2 stayed beside I0 after I0 shrank")
	}
}

func TestMasonryFollowsItsItems(t *testing.T) {
	items := ui.NewSignalFunc([]string{"I0", "I1"}, slices.Equal)
	tt := uitest.Open(t, func() {
		Masonry(two, items, same[string], func(v string) { block(v, func() float32 { return 20 }) })
	}, 400, 400)
	tt.Advance(time2s)
	items.Set([]string{"I2", "I0", "I1"})
	tt.Frame()
	tt.Advance(time2s)
	i0, i1, i2 := uitest.Find(t, tt, "I0"), uitest.Find(t, tt, "I1"), uitest.Find(t, tt, "I2")
	if i2.X >= i0.X || i2.Y != i0.Y || i1.X != i2.X || i1.Y <= i2.Y {
		t.Errorf("placement %v %v %v", i2, i0, i1)
	}
	items.Set([]string{"I1"})
	tt.Frame()
	tt.Advance(time2s)
	items.Set([]string{"I1", "I2"})
	tt.Frame()
	tt.Advance(time2s)
	i1, i2 = uitest.Find(t, tt, "I1"), uitest.Find(t, tt, "I2")
	if tt.HasText("I0") || i1.X != 0 || i2.X <= i1.X || i1.Y != i2.Y {
		t.Errorf("after a removal and a return: %v %v", i1, i2)
	}
}

func TestMasonrySettlesOnAnEmptyItem(t *testing.T) {
	full := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		Masonry(two, []string{"I0", "I1", "I2"}, same[string], func(v string) {
			if v == "I0" {
				ui.Show(full, func() { ui.Box().Style(s.Height(120)) })
				return
			}
			block(v, func() float32 { return 20 })
		})
	}, 400, 400)
	tt.Advance(time2s)
	full.Set(false)
	tt.Frame()
	uitest.Rests(t, tt, "Masonry with an emptied item")
	if uitest.Find(t, tt, "I2").Y >= uitest.Find(t, tt, "I1").Y+20 {
		t.Error("I2 did not move into the emptied column")
	}
}

func TestMasonryGapFollowsTheSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		Masonry(two, []string{"I0", "I1", "I2"}, same[string], func(v string) { ui.Box().Label(v).Style(s.Height(20)) })
	}, 400, 400)
	gap := func(want float32) {
		t.Helper()
		i0, i1, i2 := uitest.Find(t, tt, "I0"), uitest.Find(t, tt, "I1"), uitest.Find(t, tt, "I2")
		if x, y := i1.X-i0.X-i0.W, i2.Y-i0.Y-i0.H; abs(x-want) > 0.5 || abs(y-want) > 0.5 {
			t.Errorf("gaps %v and %v, want %v", x, y, want)
		}
	}
	gap(12)
	spaced(tt, c.SetTheme, 5)
	gap(15)
}

func TestMasonrySettlesAtZeroWidth(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(0), s.Overflow(s.ClipX)).Children(func() {
			Masonry(two, []string{"I0", "I1"}, same[string], func(v string) { block(v, func() float32 { return 20 }) })
		})
	}, 400, 400)
	uitest.Rests(t, tt, "zero-width Masonry")
}
