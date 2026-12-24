package chart

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// wheelCase is a drawing and where its part lies.
type wheelCase struct {
	name string
	view func(at *ui.Signal[int]) ui.Element
	// x, y run 0 to 1 over the box.
	x, y   float32
	picked int
}

func (k wheelCase) title() string { return k.name }

func wheelCases() []wheelCase {
	day := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	names, vs := []string{"iOS", "Web", "Mac"}, []float64{6, 3, 1}
	type at = *ui.Signal[int]
	return []wheelCase{
		// Top left cell belongs to the first name.
		{"Waffle", func(a at) ui.Element { return Waffle("x", []string{"a", "b"}, []float64{3, 1}, a, WaffleOptions{}) }, 0.03, 0.03, 0},
		// The outer ring's arc starts at twelve.
		{"Rings", func(a at) ui.Element { return Rings("x", []string{"a", "b"}, []float64{0.5, 0.9}, a, RingsOptions{}) }, 0.55, 0.06, 0},
		// The middle of three circles is ABC.
		{"Venn", func(a at) ui.Element {
			return Venn("x", []string{"A", "B", "C"}, []float64{1, 2, 3, 4, 5, 6, 7}, a, VennOptions{})
		}, 0.5, 0.5, 6},
		// March 1 2026 is a Sunday: column 0, row 0.
		{"YearHeat", func(a at) ui.Element {
			return YearHeat("x", day, []float64{1, 2, 3, 4, 5, 6, 7, 8}, a, YearHeatOptions{})
		}, 0.02, 0.05, 0},
		{"Pie", func(a at) ui.Element { return Pie("x", names, vs, a, PieOptions{}) }, 0.634, 0.321, 0},
		{"Donut", func(a at) ui.Element { return Donut("x", names, vs, a, DonutOptions{}) }, 0.634, 0.143, 0},
		{"PolarArea", func(a at) ui.Element { return PolarArea("x", names, vs, a, PolarAreaOptions{}) }, 0.589, 0.232, 0},
		{"RadialBars", func(a at) ui.Element { return RadialBars("x", names, vs, a, RadialBarsOptions{}) }, 0.589, 0.071, 0},
		{"Sunburst", func(a at) ui.Element {
			return Sunburst("x", []Node{{Name: "iOS", Children: []Node{{Name: "Phone", Value: 4}, {Name: "Pad", Value: 2}}}, {Name: "Web", Value: 3}}, a, SunburstOptions{})
		}, 0.589, 0.321, 0},
		{"Radar", func(a at) ui.Element {
			return Radar("x", names, []Series{{Name: "Ada", Values: vs}}, a, RadarOptions{})
		}, 0.5, 0.277, 0},
	}
}

func TestShapePicks(t *testing.T) {
	runAll(t, wheelCases(), wheelCase.title, func(t *testing.T, k wheelCase) {
		at, changed := none(), 0
		tt := uitest.Open(t, func() { k.view(at).OnChange(func() { changed++ }) }, 500, 500)
		uitest.Settles(t, tt, "chart")
		before := uitest.Baseline()
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if at.Peek() != 1 || changed != 1 {
			t.Fatalf("keys picked %d, want 1; changed %d", at.Peek(), changed)
		}
		r := uitest.Find(t, tt, "x")
		p := pt(r.X+r.W*k.x, r.Y+r.H*k.y)
		tt.MoveTo(p)
		tt.Frame()
		tt.ClickAt(p)
		if at.Peek() != k.picked || changed != 2 {
			t.Errorf("click picked %d, want %d; changed %d", at.Peek(), k.picked, changed)
		}
		uitest.Cues(t, before, sound.Select, sound.Select)
		uitest.Rests(t, tt, "pick")
	})
}

func TestWheelOutsideChoiceShows(t *testing.T) {
	runAll(t, wheelCases(), wheelCase.title, func(t *testing.T, k wheelCase) {
		at := none()
		tt := uitest.Open(t, func() { k.view(at) }, 500, 500)
		uitest.Settles(t, tt, "chart")
		plain := string(tt.Image().Pix)
		at.Set(1)
		tt.Frame()
		uitest.Rests(t, tt, "choice")
		if string(tt.Image().Pix) == plain {
			t.Error("the choice does not show")
		}
	})
}

func TestWheelSpacingScales(t *testing.T) {
	runAll(t, wheelCases(), wheelCase.title, func(t *testing.T, k wheelCase) {
		wide := func(spacing float32) float32 {
			tt := uitest.Open(t, func() {
				th := *ui.LightTheme()
				th.Spacing = spacing
				ui.Current().SetTheme(&th)
				k.view(none())
			}, 700, 700)
			uitest.Rests(t, tt, "chart")
			return uitest.Find(t, tt, "x").W
		}
		if a, b := wide(4), wide(6); math.Abs(float64(b/a-1.5)) > 0.05 {
			t.Errorf("width %v at 4, %v at 6", a, b)
		}
	})
}

func TestSizesValidate(t *testing.T) {
	n, v := []string{"a", "b"}, []float64{1, 2}
	ran := 0
	for _, size := range []float32{-1, float32(math.NaN())} {
		for name, fn := range map[string]func(){
			"Pie":        func() { Pie("x", n, v, none(), PieOptions{Size: size}) },
			"Waffle":     func() { Waffle("x", n, v, none(), WaffleOptions{Size: size}) },
			"Rings":      func() { Rings("x", n, []float64{0.1, 0.2}, none(), RingsOptions{Size: size}) },
			"Venn":       func() { Venn("x", n, []float64{1, 2, 3}, none(), VennOptions{Size: size}) },
			"PolarArea":  func() { PolarArea("x", n, v, none(), PolarAreaOptions{Size: size}) },
			"RadialBars": func() { RadialBars("x", n, v, none(), RadialBarsOptions{Size: size}) },
			"Sunburst":   func() { Sunburst("x", []Node{{Name: "a", Value: 1}}, none(), SunburstOptions{Size: size}) },
			"Radar": func() {
				Radar("x", []string{"a", "b", "c"}, []Series{{Name: "s", Values: []float64{1, 2, 3}}}, none(), RadarOptions{Size: size})
			},
			"GaugeChart": func() { GaugeChart("x", 1, 0, 2, GaugeChartOptions{Size: size}) },
			"YearHeat":   func() { YearHeat("x", time.Unix(0, 0), v, none(), YearHeatOptions{Cell: size}) },
			"Sparkline":  func() { Sparkline("x", v, SparklineOptions{Width: size}) },
			"SparkBars":  func() { SparkBars("x", v, SparkBarsOptions{Height: size}) },
		} {
			ran++
			panics(t, "chart: "+name+" \"x\" sizes must be finite and not negative", fn)
		}
		panics(t, "chart: Height must be finite and not negative", func() { Bars("x", n, v, none(), BarsOptions{Height: size}) })
	}
	if ran != 24 {
		t.Errorf("%d cases ran", ran)
	}
}

func TestShares(t *testing.T) {
	if got := shares([]float64{1, 1, 1}, 100); !slices.Equal(got, []int{34, 33, 33}) {
		t.Errorf("thirds %v", got)
	}
	if got := shares([]float64{3, 1}, 100); !slices.Equal(got, []int{75, 25}) {
		t.Errorf("quarters %v", got)
	}
}

// Charts without a choice scale with Spacing too.
func TestSingleSpacingScales(t *testing.T) {
	type single struct {
		name string
		view func() ui.Element
	}
	vs, from, to := []float64{1, 4, 2, 5}, ui.NewSignal(0), ui.NewSignal(2)
	runAll(t, []single{
		{"GaugeChart", func() ui.Element { return GaugeChart("x", 1, 0, 2, GaugeChartOptions{}) }},
		{"Bullet", func() ui.Element { return Bullet("x", 1, 2, BulletOptions{}) }},
		{"Sparkline", func() ui.Element { return Sparkline("x", vs, SparklineOptions{}) }},
		{"SparkBars", func() ui.Element { return SparkBars("x", vs, SparkBarsOptions{}) }},
		{"Streaming", func() ui.Element { return Streaming("x", vs, StreamingOptions{}) }},
		{"ZoomChart", func() ui.Element { return ZoomChart("x", months, two, from, to, ZoomChartOptions{}) }},
		{"ChartCard", func() ui.Element {
			return ChartCard("x", "1", 1, ChartCardOptions{}, func() { Bars("in", months, two[0].Values, none(), BarsOptions{}) })
		}},
	}, func(k single) string { return k.name }, func(t *testing.T, k single) {
		high := func(spacing float32) float32 {
			var root ui.Element
			tt := uitest.Open(t, func() {
				th := *ui.LightTheme()
				th.Spacing = spacing
				ui.Current().SetTheme(&th)
				root = k.view()
			}, 700, 700)
			uitest.Rests(t, tt, "chart")
			return root.LayoutBounds().H
		}
		if a, b := high(4), high(6); b < a*1.15 {
			t.Errorf("height %v at 4, %v at 6", a, b)
		}
	})
}
