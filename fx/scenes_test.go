package fx

import (
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func hi() { ui.Text("Hi") }

// loopers are the fills that never rest, by name.
var loopers = []struct {
	name string
	view func() ui.Element
}{
	{"GridBackdrop", func() ui.Element { return GridBackdrop(hi) }},
	{"DotBackdrop", func() ui.Element { return DotBackdrop(hi) }},
	{"GradientBackdrop", func() ui.Element { return GradientBackdrop(hi) }},
	{"Aurora", func() ui.Element { return Aurora(hi) }},
	{"Starfield", func() ui.Element { return Starfield(hi) }},
	{"Particles", func() ui.Element { return Particles(hi) }},
	{"Snowfall", func() ui.Element { return Snowfall(hi) }},
	{"Rainfall", func() ui.Element { return Rainfall(hi) }},
	{"Bubbles", func() ui.Element { return Bubbles(hi) }},
	{"Meteors", func() ui.Element { return Meteors(hi) }},
	{"Sparkles", func() ui.Element { return Sparkles(hi) }},
	{"BorderBeam", func() ui.Element { return BorderBeam(hi) }},
	{"ConicBorder", func() ui.Element { return ConicBorder(hi) }},
	{"ShineBorder", func() ui.Element { return ShineBorder(hi) }},
	{"RetroGrid", func() ui.Element { return RetroGrid(hi) }},
	{"RippleBackdrop", func() ui.Element { return RippleBackdrop(hi) }},
	{"FlowingText", func() ui.Element { return FlowingText("Flowing") }},
	{"ShinyText", func() ui.Element { return ShinyText("Shiny") }},
	{"Waves", func() ui.Element { return Waves(hi) }},
	{"Blob", func() ui.Element { return Blob(hi) }},
	{"OrbitRings", func() ui.Element { return OrbitRings(hi) }},
	{"DotGlobe", func() ui.Element { return DotGlobe(hi) }},
	{"Beam", func() ui.Element { return Beam(at2(0.1, 0.7), at2(0.9, 0.7), hi) }},
	{"ShimmerSurface", func() ui.Element { return ShimmerSurface(hi) }},
	{"Grain", func() ui.Element { return Grain(hi) }},
	{"Vignette", func() ui.Element { return Vignette(hi) }},
	{"Scanlines", func() ui.Element { return Scanlines(hi) }},
	{"Halftone", func() ui.Element { return Halftone(hi) }},
	{"Stripes", func() ui.Element { return Pattern(PatternOptions{}, hi) }},
	{"Checks", func() ui.Element { return Pattern(PatternOptions{Kind: checks}, hi) }},
	{"MatrixRain", func() ui.Element { return MatrixRain(hi) }},
	{"LightRays", func() ui.Element { return LightRays(hi) }},
	{"ConicSpin", func() ui.Element { return ConicSpin(hi) }},
	{"Plasma", func() ui.Element { return Plasma(hi) }},
	{"Mesh", func() ui.Element { return Mesh(hi) }},
}

func checks() PatternKind { return Checks }

func TestScenesMove(t *testing.T) {
	ran := 0
	for _, l := range loopers {
		box := "scene"
		if l.name == "FlowingText" || l.name == "ShinyText" {
			box = strings.TrimSuffix(l.name, "Text")
		}
		t.Run(l.name, func(t *testing.T) {
			ran++
			checkScene(t, l.name, box, l.view)
		})
	}
	if ran == 0 {
		t.Error("no scene ran")
	}
}

// checkScene checks the loop, the box and reduced motion.
func checkScene(t *testing.T, name, box string, view func() ui.Element) {
	t.Helper()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			if e := view(); box == "scene" {
				e.Label("scene")
			}
		})
	}, 300, 220)
	if box == "scene" {
		uitest.Find(t, tt, "Hi")
	}
	moves(t, tt, name)
	r := uitest.Find(t, tt, box)
	// One pixel more holds the antialiased edge.
	r = ui.Rect{X: r.X - 1, Y: r.Y - 1, W: r.W + 2, H: r.H + 2}
	if out := ink(tt, ui.Rect{W: 300, H: 220}) - ink(tt, r); out != 0 {
		t.Errorf("%s paints %d pixels outside its box", name, out)
	}
	holds(t, tt, name)
	tt.SetReduceMotion(false)
	tt.Frame()
	moves(t, tt, name+" with motion back on")
	light := shot(tt)
	tt.SetReduceMotion(true)
	tt.SetDark(true)
	tt.Advance(0)
	dark := ui.DarkTheme().Background
	if !near(pixel(tt, 5, 5), dark) || shot(tt) == light {
		t.Errorf("%s: window %v in the dark, want %v", name, pixel(tt, 5, 5), dark)
	}
}

func TestGridBackdropDrawsHairlines(t *testing.T) {
	tt := uitest.Open(t, func() { GridBackdrop(empty) }, 300, 200)
	if n := count(tt, ui.Rect{W: 300, H: 160}, ui.LightTheme().Border); n < 300 {
		t.Errorf("grid lines: %d border pixels", n)
	}
}

func TestGradientBackdropBlends(t *testing.T) {
	tt := uitest.Open(t, func() { GradientBackdrop(empty) }, 300, 200)
	a, b := pixel(tt, 4, 4), pixel(tt, 296, 156)
	if same(a, b) || same(a, ui.LightTheme().Background) {
		t.Errorf("corners %v and %v", a, b)
	}
	for _, dark := range []bool{false, true} {
		th := ui.LightTheme()
		if dark {
			th = ui.DarkTheme()
		}
		tt.SetReduceMotion(true)
		tt.SetDark(dark)
		tt.Frame()
		if a, want := pixel(tt, 296, 156), th.Surface; weight(tt, ui.Rect{X: 296, Y: 156, W: 1, H: 1}, want) > 12 {
			t.Errorf("dark %v: far corner %v, want about %v", dark, a, want)
		}
	}
}

func TestRetroGridBelowHorizon(t *testing.T) {
	tt := uitest.Open(t, func() { RetroGrid(empty) }, 300, 200)
	bg := ui.LightTheme().Background
	if count(tt, ui.Rect{W: 300, H: 60}, bg) != 300*60 || count(tt, ui.Rect{Y: 80, W: 300, H: 80}, bg) == 300*80 {
		t.Error("grid not confined below the horizon")
	}
}

func TestBackdropsNeedContent(t *testing.T) {
	for want, view := range map[string]func(){
		"fx: a backdrop needs content":  func() { Starfield(nil) },
		"fx: BorderBeam needs content":  func() { BorderBeam(nil) },
		"fx: ConicBorder needs content": func() { ConicBorder(nil) },
		"fx: ShineBorder needs content": func() { ShineBorder(nil) },
		"fx: Sparkles needs content":    func() { Sparkles(nil) },
	} {
		uitest.Panics(t, want, func() { render(view) })
	}
}

func TestMovingBordersAreSharp(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 2} {
		tt := uitest.Open(t, func() {
			ui.Column().Style(s.Padding(10)).Children(func() {
				ConicBorder(func() { ui.Box().Style(s.Size(40, 20.4)) })
			})
		}, 120, 100)
		tt.SetScale(scale)
		tt.SetReduceMotion(true)
		tt.Frame()
		img, bg := tt.Image(), ui.LightTheme().Background
		x, runs := int(40*scale), []int{0}
		for y := range img.Rect.Dy() {
			if lit(tt, x, y, bg) {
				runs[len(runs)-1]++
			} else if runs[len(runs)-1] > 0 {
				runs = append(runs, 0)
			}
		}
		if want := int(2*scale + 0.5); len(runs) != 3 || runs[0] != want || runs[1] != want {
			t.Errorf("scale %v: edges %v pixels thick, want %d twice", scale, runs, want)
		}
	}
}

func TestScenesFollowTheSpacing(t *testing.T) {
	var c *ui.Context
	tt := uitest.Open(t, func() {
		c = ui.Current()
		GridBackdrop(empty).Label("grid")
		ConicBorder(func() { ui.Box().Style(s.Size(40, 40)).Label("inner") }).Label("ring")
	}, 300, 400)
	check := func(unit float32) {
		t.Helper()
		grid, ring, inner := uitest.Find(t, tt, "grid"), uitest.Find(t, tt, "ring"), uitest.Find(t, tt, "inner")
		if in := 4.5 * unit; grid.H != 40*unit || inner.X-ring.X != in || ring.W != 40+2*in {
			t.Errorf("spacing %v: grid %v, ring %v, inner %v", unit, grid, ring, inner)
		}
		border := ui.LightTheme().Border
		if x := int(6 * unit); !near(pixel(tt, x, 3), border) || near(pixel(tt, x+2, 3), border) {
			t.Errorf("spacing %v: no grid line at %d", unit, x)
		}
	}
	tt.SetReduceMotion(true)
	tt.Frame()
	check(4)
	th := *ui.LightTheme()
	th.Spacing = 5
	c.SetTheme(&th)
	tt.Frame()
	check(5)
}

func TestScenesFollowTheRadius(t *testing.T) {
	var c *ui.Context
	tt := still(t, func(content func()) ui.Element {
		c = ui.Current()
		return Plasma(content)
	})
	bg := ui.LightTheme().Background
	for _, radius := range []float32{0, 40, 0} {
		th := *ui.LightTheme()
		th.Radius = radius
		c.SetTheme(&th)
		tt.Frame()
		if square := lit(tt, 4, 4, bg); square != (radius == 0) || !lit(tt, 60, 60, bg) {
			t.Errorf("radius %v: corner painted %v, middle %v", radius, square, lit(tt, 60, 60, bg))
		}
	}
}

func TestBoxesFollowTheRadius(t *testing.T) {
	light := ui.LightTheme()
	for name, o := range map[string]struct {
		view   func(content func()) ui.Element
		corner s.Color
	}{
		"ShimmerSurface": {ShimmerSurface, light.Surface}, "BorderBeam": {BorderBeam, light.Border},
		"ShineBorder": {ShineBorder, light.Border}, "MagicCard": {MagicCard, light.Border},
	} {
		var c *ui.Context
		tt := uitest.Open(t, func() {
			c = ui.Current()
			ui.Column().Style(s.Padding(20)).Children(func() {
				o.view(func() { ui.Box().Style(s.Size(100, 160)) }).Label("box")
			})
		}, 300, 260)
		tt.SetReduceMotion(true)
		tt.Advance(time.Second)
		for _, radius := range []float32{0, 40, 0} {
			th := *light
			th.Radius = radius
			c.SetTheme(&th)
			tt.Frame()
			r := uitest.Find(t, tt, "box")
			corner := pixel(tt, int(r.X+r.W)-1, int(r.Y+r.H)-1)
			if square := near(corner, o.corner); square != (radius == 0) {
				t.Errorf("%s at radius %v: corner %v, square %v", name, radius, corner, square)
			}
		}
	}
}
