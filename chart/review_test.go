package chart

import (
	"math"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

func TestSunburstHitsShownAngles(t *testing.T) {
	vs, at := followed([]float64{9, 1}), none()
	tt := uitest.Open(t, func() {
		Sunburst("Users", func() []Node { return []Node{{Name: "a", Value: vs.Get()[0]}, {Name: "b", Value: vs.Get()[1]}} }, at, SunburstOptions{})
	}, 500, 500)
	uitest.Settles(t, tt, "sunburst")
	r := uitest.Find(t, tt, "Users")
	vs.Set([]float64{1, 9})
	tt.Frame()
	tt.Advance(16 * time.Millisecond)
	tt.ClickAt(pt(r.X+r.W/2, r.Y+r.W/2+60))
	if at.Peek() != 0 {
		t.Errorf("click on the shown a picked %d", at.Peek())
	}
}

// growCase is a growing wheel and a spot to click.
type growCase struct {
	name   string
	view   func(at *ui.Signal[int])
	turn   float64
	reach  func(w float32) float32
	picked int
}

func TestWheelHitsWhileGrowing(t *testing.T) {
	const ms = 150
	g := ui.EaseOut(float32(ms) / 700)
	if 1.5*float64(g) >= 1 {
		t.Fatalf("grow-in %v too far along for these spots", g)
	}
	pair, nodes := []string{"a", "b"}, []Node{{Name: "a", Value: 1}, {Name: "b", Value: 1}}
	even := []float64{1, 1}
	runAll(t, []growCase{
		{"Pie", func(at *ui.Signal[int]) { Pie("x", pair, even, at, PieOptions{}) },
			1.5 * math.Pi * float64(g), func(w float32) float32 { return w / 4 }, 1},
		{"Sunburst", func(at *ui.Signal[int]) { Sunburst("x", nodes, at, SunburstOptions{}) },
			1.5 * math.Pi * float64(g), func(w float32) float32 { return w / 4 }, 1},
		{"PolarArea", func(at *ui.Signal[int]) { PolarArea("x", pair, even, at, PolarAreaOptions{}) },
			0.5 * math.Pi, func(w float32) float32 { return w * 0.4 }, -1},
		{"RadialBars", func(at *ui.Signal[int]) { RadialBars("x", pair, even, at, RadialBarsOptions{}) },
			1.3 * math.Pi, func(w float32) float32 { o := w/2 - 4; return o - o*0.75/2*0.4 }, -1},
	}, func(k growCase) string { return k.name }, func(t *testing.T, k growCase) {
		at := none()
		tt := uitest.Open(t, func() { k.view(at) }, 500, 500)
		r := uitest.Find(t, tt, "x")
		tt.Advance(ms * time.Millisecond)
		d := k.reach(r.W)
		p := pt(r.X+r.W/2+d*float32(math.Sin(k.turn)), r.Y+r.W/2-d*float32(math.Cos(k.turn)))
		tt.MoveTo(p)
		tt.ClickAt(p)
		if at.Peek() != k.picked {
			t.Errorf("click on the drawn shape picked %d, want %d", at.Peek(), k.picked)
		}
	})
}

func TestLiftedSliceHits(t *testing.T) {
	for _, donut := range []bool{false, true} {
		at := none()
		var outer, lift float32
		tt := uitest.Open(t, func() {
			themed(&lift, func(t *ui.Theme) float32 { return t.Space(1.5) })
			themed(&outer, func(t *ui.Theme) float32 { return t.Space(56)/2 - t.Space(2) })
			if donut {
				Donut("x", []string{"a", "b"}, []float64{1, 1}, at, DonutOptions{})
			} else {
				Pie("x", []string{"a", "b"}, []float64{1, 1}, at, PieOptions{})
			}
		}, 500, 500)
		at.Set(0)
		tt.Frame()
		uitest.Settles(t, tt, "lift")
		r := uitest.Find(t, tt, "x")
		at.Set(-1)
		tt.Frame()
		before := uitest.Baseline()
		mid := mc.Pie([]float64{1, 1}, 0.02)[0].Mid()
		tt.ClickAt(pt(mc.Polar(r.X+r.W/2, r.Y+r.W/2, outer+lift/2, mid)))
		if at.Peek() != 0 {
			t.Errorf("donut %v: click on the lifted strip picked %d", donut, at.Peek())
		}
		uitest.Cues(t, before, sound.Select)
	}
}

// springCase is a chart of a value that flips.
type springCase struct {
	name string
	view func(v func(off, on float64) float64)
}

func TestValuesSpring(t *testing.T) {
	type get = func(off, on float64) float64
	runAll(t, []springCase{
		{"Sunburst", func(v get) {
			Sunburst("x", func() []Node { return []Node{{Name: "a", Value: 3}, {Name: "b", Value: v(2, 5)}} }, none(), SunburstOptions{})
		}},
		{"Violin", func(v get) {
			Violin("x", func() []Group { return []Group{{"a", []float64{1, v(2, 2.5), 3}}, {"b", []float64{0, 10}}} }, none(), ViolinOptions{})
		}},
		{"Candles", func(v get) {
			Candles("x", func() []Candle {
				return []Candle{{"a", 10, 14, 9, 13}, {"b", 13, 15, v(11, 10), 12}, {"c", 12, 16, 12, 15}}
			}, none(), CandlesOptions{})
		}},
		{"BoxPlot", func(v get) {
			BoxPlot("x", func() []Group { return []Group{{"a", []float64{v(1, 1.5), 2, 3, 4, 5}}, {"b", []float64{0, 5, 10}}} }, none(), BoxPlotOptions{})
		}},
		{"Waffle", func(v get) {
			Waffle("x", []string{"a", "b"}, func() []float64 { return []float64{3, v(1, 3)} }, none(), WaffleOptions{})
		}},
		{"Rings", func(v get) {
			Rings("x", []string{"a"}, func() []float64 { return []float64{v(0.2, 0.8)} }, none(), RingsOptions{})
		}},
		{"Lollipop", func(v get) {
			Lollipop("x", months, func() []float64 { return []float64{3, v(1, 3), 2} }, none(), LollipopOptions{})
		}},
		{"Dendrogram", func(v get) {
			Dendrogram("x", []string{"a", "b", "c"}, func() []Join { return []Join{{0, 1, v(1, 2)}, {3, 2, 3}} }, none(), DendrogramOptions{})
		}},
		{"Bump", func(v get) {
			Bump("x", months, func() []Series { return []Series{web, {Name: "App", Values: []float64{1, v(2, 9), 4}}} }, none(), BumpOptions{})
		}},
	}, func(k springCase) string { return k.name }, func(t *testing.T, k springCase) {
		flip := ui.NewSignal(false)
		tt := uitest.Open(t, func() {
			k.view(func(off, on float64) float64 {
				if flip.Get() {
					return on
				}
				return off
			})
		}, 500, 400)
		uitest.Settles(t, tt, "chart")
		old := string(tt.Image().Pix)
		flip.Set(true)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		mid := string(tt.Image().Pix)
		uitest.Settles(t, tt, "spring")
		if end := string(tt.Image().Pix); mid == end || old == end {
			t.Error("new values snapped or do not show")
		}
	})
}

func TestSankeyNodesGrow(t *testing.T) {
	tt := uitest.Open(t, func() {
		Sankey("x", []string{"Ads", "Site", "Buy"}, []Flow{{0, 1, 5}, {1, 2, 3}}, none(), SankeyOptions{})
	}, 500, 400)
	tt.Advance(100 * time.Millisecond)
	early := uitest.Find(t, tt, "Ads: 5")
	uitest.Settles(t, tt, "sankey")
	if late := uitest.Find(t, tt, "Ads: 5"); early.H >= late.H-1 {
		t.Errorf("node did not grow: %v then %v", early, late)
	}
}

func TestLinePaintStaysInPlot(t *testing.T) {
	vs := followed([]float64{8, 2, 10})
	var accent s.Color
	tt := uitest.Open(t, func() {
		themed(&accent, func(t *ui.Theme) s.Color { return t.Accent })
		ui.Column().Style(s.Padding(60)).Children(func() {
			Line("Visits", months, func() []Series { return []Series{{Name: "Web", Values: vs.Get()}} }, none(), LineOptions{})
		})
	}, 500, 400)
	uitest.Settles(t, tt, "line")
	vs.Set([]float64{1, 2, 1})
	tt.Frame()
	r := uitest.Find(t, tt, "Visits")
	if inkedIn(tt, r, accent) == 0 {
		t.Fatal("no series pixels in the plot")
	}
	for range 10 {
		tt.Advance(16 * time.Millisecond)
		if n := inkedIn(tt, ui.Rect{X: r.X, Y: 0, W: r.W, H: r.Y}, accent); n > 0 {
			t.Fatalf("%d series pixels above the plot", n)
		}
	}
}

func TestTreemapNests(t *testing.T) {
	at := none()
	tt := uitest.Open(t, func() {
		Treemap("Disk", []Node{
			{Name: "Photos", Children: []Node{{Name: "Old", Value: 4}, {Name: "New", Value: 2}}},
			{Name: "Music", Value: 3},
		}, at, TreemapOptions{})
	}, 500, 400)
	uitest.Settles(t, tt, "treemap")
	parent, kid := uitest.Find(t, tt, "Photos: 6"), uitest.Find(t, tt, "Old: 4")
	if kid.X < parent.X || kid.Y <= parent.Y || kid.X+kid.W > parent.X+parent.W || kid.Y+kid.H > parent.Y+parent.H {
		t.Fatalf("child %v not inside parent %v", kid, parent)
	}
	uitest.Click(t, tt, "Old: 4")
	if at.Peek() != 1 {
		t.Errorf("at %d, want the child's 1", at.Peek())
	}
}

func TestTipsTakeWords(t *testing.T) {
	tt := uitest.Open(t, func() {
		Candles("k", candles[:2], none(), CandlesOptions{Tip: "%s: o %s h %s b %s c %s"})
		BoxPlot("b", []Group{{"Jan", []float64{1, 2, 3}}}, none(), BoxPlotOptions{Tip: "%s: mediana %s (%s–%s)"})
	}, 500, 700)
	uitest.Settles(t, tt, "charts")
	uitest.Find(t, tt, "Jan: o 10 h 14 b 9 c 13")
	uitest.Find(t, tt, "Jan: mediana 2 (1.5–2.5)")
	tt = uitest.Open(t, func() {
		Violin("v", []Group{{"Jan", []float64{1, 2, 3}}, {"Feb", []float64{2, 4, 6}}}, none(), ViolinOptions{Tip: "%s: mediana %s, %d valores"})
	}, 500, 300)
	uitest.Settles(t, tt, "violin")
	feb := uitest.Find(t, tt, "Feb")
	tt.MoveTo(pt(feb.X+feb.W/2, 120))
	tt.Frame()
	if !tt.HasText("Feb: mediana 4, 3 valores") {
		t.Errorf("no tip in %q", tt.Texts())
	}
}

func TestSingleValueCharts(t *testing.T) {
	v := ui.NewSignal(40.0)
	tt := uitest.Open(t, func() {
		trend := func() []float64 { return []float64{1, 4, 2, v.Get()} }
		GaugeChart("Load", v, 0, 100, GaugeChartOptions{Bands: []float64{60, 85}})
		Bullet("Revenue", v, 50, BulletOptions{Bands: []float64{30, 60, 90}})
		Sparkline("Trend", trend, SparklineOptions{})
		SparkBars("Daily", trend, SparkBarsOptions{})
	}, 600, 600)
	uitest.Settles(t, tt, "charts")
	if !tt.HasText("40") {
		t.Fatalf("gauge value missing: %q", tt.Texts())
	}
	uitest.Find(t, tt, "Revenue: 40, target 50")
	v.Set(70)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	uitest.Settles(t, tt, "spring")
	uitest.Find(t, tt, "Revenue: 70, target 50")
	if !tt.HasText("70") {
		t.Errorf("gauge keeps its old value: %q", tt.Texts())
	}
}

func TestFlatViolin(t *testing.T) {
	d := density([]float64{0, 0, 0}, []float64{-1, 0.2, 1})
	for _, v := range d {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("density %v", v)
		}
	}
	if d[1] <= 0 {
		t.Errorf("no sample reached the grid: %v", d)
	}
}

func TestStats(t *testing.T) {
	if q := quartiles([]float64{5, 1, 3, 2, 4}); q != [5]float64{1, 2, 3, 4, 5} {
		t.Errorf("quartiles %v", q)
	}
	d := density([]float64{0, 0, 0, 10}, []float64{0, 5, 10})
	if !(d[0] > d[1] && d[1] > d[2]) {
		t.Errorf("density %v", d)
	}
	tiles, area := squarify([]float64{6, 3, 1}), 0.0
	for _, tl := range tiles {
		w, h := float64(tl[0].Hi-tl[0].Lo), float64(tl[1].Hi-tl[1].Lo)
		if w <= 0 || h <= 0 {
			t.Fatalf("empty tile %v", tl)
		}
		area += w * h
	}
	if math.Abs(area-1) > 1e-4 || math.Abs(float64((tiles[0][0].Hi-tiles[0][0].Lo)*(tiles[0][1].Hi-tiles[0][1].Lo))-0.6) > 1e-4 {
		t.Errorf("tiles %v cover %v", tiles, area)
	}
}
