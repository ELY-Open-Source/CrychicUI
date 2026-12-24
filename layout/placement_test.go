package layout

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDock(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name string
		side DockSide
	}{{"right", DockRight}, {"bottom", DockBottom}} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			open, clicked := ui.NewSignal(true), 0
			var root ui.Element
			tt := uitest.Open(t, func() {
				ui.Box().Style(s.Size(400, 200)).Children(func() {
					ui.Button("Canvas").Style(filled).OnClick(func() { clicked++ })
					root = Dock(func() DockSide { return tc.side }, open, text("Inspector"))
				})
			}, 400, 200)
			uitest.Rests(t, tt, "Dock")
			initial := root.LayoutBounds()
			rest := uitest.Find(t, tt, "Inspector")
			if tc.side == DockRight && abs(initial.X+initial.W-400) > 0.5 {
				t.Errorf("right root at %v", initial)
			}
			if tc.side == DockBottom && abs(initial.Y+initial.H-200) > 0.5 {
				t.Errorf("bottom root at %v", initial)
			}
			open.Set(false)
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			if got := root.LayoutBounds(); got != initial {
				t.Errorf("exit moved root from %v to %v", initial, got)
			}
			uitest.Settles(t, tt, "Dock exit")
			if tt.HasText("Inspector") {
				t.Error("closed dock remains")
			}
			tt.ClickAt(at(initial.X+initial.W/2, initial.Y+initial.H/2))
			if clicked != 1 {
				t.Error("closed dock blocked the canvas")
			}
			open.Set(true)
			tt.Frame()
			if r := uitest.Find(t, tt, "Inspector"); tc.side == DockRight && r.X < rest.X+50 || tc.side == DockBottom && r.Y < rest.Y+50 {
				t.Errorf("panel enters from %v, rests at %v", r, rest)
			}
			uitest.Settles(t, tt, "Dock enter")
			if r := uitest.Find(t, tt, "Inspector"); r != rest {
				t.Errorf("panel rests at %v, want %v", r, rest)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestRail(t *testing.T) {
	active, changed, before := ui.NewSignal("home"), 0, uitest.Baseline()
	items := []RailItem{{ID: "home", Icon: "house", Label: "Home"}, {ID: "search", Icon: "search", Label: "Search"}}
	tt := uitest.Open(t, func() { Rail(items, active).OnChange(func() { changed++ }) }, 300, 200)
	if home := uitest.Find(t, tt, "Home"); abs(home.X-8) > 0.5 {
		t.Errorf("rail stretched, first slot at %v", home)
	}
	uitest.Click(t, tt, "Search")
	uitest.Settles(t, tt, "Rail selection")
	if active.Peek() != "search" || changed != 1 {
		t.Errorf("active %q, changed %d", active.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
	active.Set("home")
	tt.Frame()
	uitest.Settles(t, tt, "Rail set from outside")
	if !tt.Checked("Home") || tt.Checked("Search") || changed != 1 {
		t.Errorf("from outside: home %v, search %v, changed %d", tt.Checked("Home"), tt.Checked("Search"), changed)
	}
	uitest.Click(t, tt, "Home")
	if active.Peek() != "home" || changed != 1 {
		t.Errorf("a click on the active item: active %q, changed %d", active.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap)
}

func TestRailIndicatorSlides(t *testing.T) {
	active, th := ui.NewSignal("home"), ui.LightTheme()
	items := []RailItem{{ID: "home", Icon: "house", Label: "Home"}, {ID: "search", Icon: "search", Label: "Search"}}
	tt := uitest.Open(t, func() { Rail(items, active) }, 300, 200)
	tt.Advance(time2s)
	mark := func(y int) bool { return near(tt.Image(), 1, y, th.Resolve(th.Accent)) }
	active.Set("search")
	tt.Frame()
	if !mark(12) || mark(88) {
		t.Error("the indicator did not start at the first slot")
	}
	uitest.Settles(t, tt, "Rail indicator")
	if mark(12) || !mark(56) || !mark(88) {
		t.Error("the indicator does not rest at the second slot")
	}
}

func TestTiles(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() { Tiles(80, []string{"One", "Two"}, same[string], label) })
	}, 300, 200)
	one, two := uitest.Find(t, tt, "One"), uitest.Find(t, tt, "Two")
	if one.Y != two.Y || two.X <= one.X {
		t.Errorf("tile positions %v %v", one, two)
	}
	uitest.Rests(t, tt, "Tiles")
	tt.MoveTo(at(one.X+one.W/2, one.Y+one.H/2))
	uitest.Settles(t, tt, "Tile lift")
}

func TestShowcase(t *testing.T) {
	tt := uitest.Open(t, func() { Showcase(text("Featured")) }, 300, 200)
	uitest.Settles(t, tt, "Showcase")
	r := uitest.Find(t, tt, "Featured")
	if got := r.X + r.W/2; abs(got-150) > 1 {
		t.Errorf("content center %v", got)
	}
}

func TestRatio(t *testing.T) {
	weights := ui.NewSignalFunc([]float32{1, 3}, slices.Equal)
	tt := uitest.Open(t, func() { Ratio(weights, []string{"A", "B"}, same[string], label) }, 400, 200)
	uitest.Rests(t, tt, "Ratio")
	weights.Set([]float32{3, 1})
	eases(t, tt, 109, 303, func() float32 { return uitest.Find(t, tt, "B").X })
}

func TestResponsive(t *testing.T) {
	width := ui.NewSignal[float32](500)
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Width(width.Get)).Children(func() { Responsive(400, []string{"A", "B"}, same[string], label) })
	}, 600, 300)
	tt.Advance(time2s)
	if a, b := uitest.Find(t, tt, "A"), uitest.Find(t, tt, "B"); a.Y != b.Y {
		t.Errorf("wide items stacked: %v %v", a, b)
	}
	width.Set(250)
	tt.Frame()
	uitest.Settles(t, tt, "Responsive stack")
	if a, b := uitest.Find(t, tt, "A"), uitest.Find(t, tt, "B"); b.Y <= a.Y {
		t.Errorf("narrow items remained inline: %v %v", a, b)
	}
}

func TestBreakpoint(t *testing.T) {
	slot := func(name string, color s.Color) func() {
		return func() { ui.Box().Label(name).Style(s.Size(100, 100), s.Background(color)) }
	}
	tt := uitest.Open(t, func() {
		Breakpoint(slot("Compact", s.Palette.Accent), slot("Regular", s.Palette.Danger), slot("Wide", s.Palette.Success))
	}, 500, 200)
	th := ui.LightTheme()
	tt.Advance(time2s)
	if !near(tt.Image(), 50, 50, th.Resolve(th.Accent)) {
		t.Error("compact slot missing")
	}
	for _, step := range []struct {
		name, gone string
		width      float32
		from, to   s.Color
	}{{"Regular", "Compact", 800, th.Accent, th.Danger}, {"Wide", "Regular", 1100, th.Danger, th.Success}} {
		tt.Resize(step.width, 200)
		if !tt.Animating() {
			t.Errorf("%s slot did not cross-fade", step.name)
		}
		// The first picture is one frame into the fade.
		if p := tt.Image().RGBAAt(50, 50); apart(p, th.Resolve(step.from)) >= apart(p, th.Resolve(step.to)) {
			t.Errorf("%s slot arrived opaque", step.name)
		} else if apart(p, th.Resolve(step.from)) >= apart(p, th.Resolve(th.Background)) {
			t.Errorf("%s slot left at once", step.gone)
		}
		tt.Advance(time2s)
		if !tt.HasText(step.name) || tt.HasText(step.gone) || !near(tt.Image(), 50, 50, th.Resolve(step.to)) {
			t.Errorf("%s texts %q", step.name, tt.Texts())
		}
	}
}

// apart sums the channel distances of p and c.
func apart(p color.RGBA, c s.Color) float32 {
	return abs(float32(p.R)-float32(c.R)) + abs(float32(p.G)-float32(c.G)) + abs(float32(p.B)-float32(c.B))
}

func TestStage(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(400, 300)).Children(func() {
			Stage(200, 100, func() { ui.Box().Style(filled, s.Background(s.Palette.Accent)) })
		})
	}, 400, 300)
	uitest.Settles(t, tt, "Stage scale")
	img, th := tt.Image(), ui.LightTheme()
	if !near(img, 390, 150, th.Resolve(th.Accent)) || !near(img, 10, 10, th.Resolve(th.Surface)) {
		t.Error("content was not scaled and letterboxed")
	}
}

func TestCorner(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(300, 200)).Children(func() { Corner(CornerTopRight, text("Badge")) })
	}, 300, 200)
	uitest.Settles(t, tt, "Corner pop")
	if r := uitest.Find(t, tt, "Badge"); r.X < 150 || r.Y > 100 {
		t.Errorf("badge at %v", r)
	}
}

func TestFloat(t *testing.T) {
	x, y := ui.NewSignal(40.0), ui.NewSignal(30.0)
	tt := uitest.Open(t, func() {
		ui.Box().Style(s.Size(300, 200)).Children(func() { Float(x, y, text("Pin")) })
	}, 300, 200)
	check := func(wx, wy float32) {
		t.Helper()
		if r := uitest.Find(t, tt, "Pin"); abs(r.X-wx) > 0.5 || abs(r.Y-wy) > 0.5 {
			t.Errorf("pin at %v, want %v, %v", r, wx, wy)
		}
	}
	check(40, 30)
	uitest.Rests(t, tt, "Float")
	x.Set(160)
	y.Set(80)
	tt.Frame()
	uitest.Settles(t, tt, "Float offset")
	check(160, 80)
}
