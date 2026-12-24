package chart

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// spread is the height ink k covers down column x.
func spread(tt *ui.Tester, x int, r ui.Rect, k s.Color) int {
	img := tt.Image()
	top, bot := -1, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		if p := img.RGBAAt(x, y); near(p.R, k.R) && near(p.G, k.G) && near(p.B, k.B) {
			if top < 0 {
				top = y
			}
			bot = y
		}
	}
	return bot - top
}

// rides checks marks and line stay together while values change.
func rides(t *testing.T, tt *ui.Tester, x int, plot ui.Rect, ink s.Color, dot float32, change func()) {
	t.Helper()
	most := int(dot) + 6
	if n := spread(tt, x, plot, ink); n < 0 || n > most {
		t.Fatalf("settled: ink spans %d px, want 0-%d", n, most)
	}
	still := tt.Image()
	change()
	tt.Frame()
	for _, ms := range []int{16, 34, 50, 50, 50, 100} {
		tt.Advance(time.Duration(ms) * time.Millisecond)
		if n := spread(tt, x, plot, ink); n < 0 || n > most {
			t.Fatalf("mid-spring: ink spans %d px, want the mark on the line (0-%d)", n, most)
		}
	}
	if string(still.Pix) == string(tt.Image().Pix) {
		t.Error("nothing moved")
	}
}

func TestComboDotsRideLine(t *testing.T) {
	line := followed([]float64{0, 5, 10})
	var ink s.Color
	tt := uitest.Open(t, func() {
		themed(&ink, func(t *ui.Theme) s.Color { return tone(t, 1) })
		Combo("x", months, func() Series { return Series{Name: "Bars", Values: []float64{1, 1, 10}} },
			func() Series { return Series{Name: "Line", Values: line.Get()} }, none(), ComboOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	bar := uitest.Find(t, tt, "Feb: Bars 1, Line 5")
	rides(t, tt, int(bar.X+bar.W/2), uitest.Find(t, tt, "x"), ink, 12, func() { line.Set([]float64{0, 5, 40}) })
}

func TestRangeBandRingRidesLine(t *testing.T) {
	far := ui.NewSignal(false)
	pick := func(near, off []float64) func() []float64 {
		return func() []float64 {
			if far.Get() {
				return off
			}
			return near
		}
	}
	var ink s.Color
	tt := uitest.Open(t, func() {
		themed(&ink, func(t *ui.Theme) s.Color { return t.Accent })
		RangeBand("x", months, pick([]float64{1, 5, 10}, []float64{1, 5, 40}), pick([]float64{0, 4, 9}, []float64{0, 4, 39}),
			pick([]float64{2, 6, 11}, []float64{2, 6, 41}), ui.NewSignal(1), RangeBandOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	feb := uitest.Find(t, tt, "Feb")
	rides(t, tt, int(feb.X+feb.W/2), uitest.Find(t, tt, "x"), ink, 12, func() { far.Set(true) })
}

func TestThresholdPointsRideLine(t *testing.T) {
	vs := followed([]float64{0, 5, 10})
	var ink s.Color
	tt := uitest.Open(t, func() {
		themed(&ink, func(t *ui.Theme) s.Color { return tone(t, 0) })
		Threshold("x", months, vs, 8, none(), ThresholdOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	feb := uitest.Find(t, tt, "Feb")
	rides(t, tt, int(feb.X+feb.W/2), uitest.Find(t, tt, "x"), ink, 12, func() { vs.Set([]float64{0, 5, 40}) })
}

func TestTreeLinksMeetBoxes(t *testing.T) {
	n := ui.NewSignal(2)
	var ink s.Color
	tt := uitest.Open(t, func() {
		themed(&ink, func(t *ui.Theme) s.Color { return t.Border })
		TreeDiagram("x", func() []Node {
			kids := []Node{{Name: "b", Value: 1}, {Name: "c", Value: 1}, {Name: "d", Value: 1}, {Name: "e", Value: 1}}
			return []Node{{Name: "a", Children: kids[:n.Get()]}}
		}, none(), TreeDiagramOptions{})
	}, 500, 340)
	uitest.Settles(t, tt, "chart")
	from := uitest.Find(t, tt, "b")
	n.Set(4)
	tt.Frame()
	for _, ms := range []int{16, 34, 50} {
		tt.Advance(time.Duration(ms) * time.Millisecond)
		b := uitest.Find(t, tt, "b")
		p := tt.Image().RGBAAt(int(b.X+b.W/2), int(b.Y)-2)
		if !(near(p.R, ink.R) && near(p.G, ink.G) && near(p.B, ink.B)) {
			t.Fatalf("mid-move: no link just above box b (pixel %v, link %v)", p, ink)
		}
	}
	if b := uitest.Find(t, tt, "b"); b.X >= from.X-4 {
		t.Errorf("box b did not make room: %v from %v", b, from)
	}
	uitest.Rests(t, tt, "tree")
	uitest.Find(t, tt, "e")
}
