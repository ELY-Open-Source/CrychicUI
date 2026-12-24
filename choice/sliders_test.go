package choice

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func num(v float64) *ui.Signal[float64] { return ui.NewSignal(v) }

// point is at fx and fy of r.
func point(r ui.Rect, fx, fy float32) ui.Point { return ui.Point{X: r.X + r.W*fx, Y: r.Y + r.H*fy} }

func TestValueSliderTicksOnRelease(t *testing.T) {
	v := num(20)
	changes, changed := count()
	var el ui.Element
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(40)).Children(func() {
			el = ValueSlider("Volume", v, 0, 100, ValueSliderOptions{}).OnChange(changed).Style(s.Width(220))
		})
	}, 320, 140)
	r := el.LayoutBounds()
	before := uitest.Baseline()
	tt.Press(point(r, 0.2, 0.5), 0)
	tt.MoveTo(point(r, 0.5, 0.5))
	tt.MoveTo(point(r, 0.8, 0.5))
	if v.Peek() < 70 || v.Peek() > 90 {
		t.Fatalf("value %v after drag", v.Peek())
	}
	tt.Frame()
	if !tt.HasText(fmt.Sprintf("%.0f", v.Peek())) {
		t.Errorf("bubble lacks the value: %q", tt.Texts())
	}
	uitest.Cues(t, before)
	past := ui.Point{X: r.X + r.W + 60, Y: r.Y + r.H/2 + 50}
	tt.MoveTo(past)
	tt.MoveTo(point(r, 0.8, 0.5))
	tt.MoveTo(past)
	if v.Peek() != 100 {
		t.Errorf("drag past the end gave %v", v.Peek())
	}
	uitest.Cues(t, before)
	tt.Release(past)
	uitest.Cues(t, before, sound.Tick)
	*changes = 0
	tt.Key(0, ui.KeyLeft)
	if v.Peek() != 99 || *changes != 1 {
		t.Errorf("Left gave %v, changes %d", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "ValueSlider bubble")
}

// A press that moves nothing plays nothing.
func TestValueSliderQuietPress(t *testing.T) {
	v := num(100)
	var el ui.Element
	tt := uitest.Open(t, uitest.Padded(func() { el = ValueSlider("Volume", v, 0, 100, ValueSliderOptions{}) }), 320, 140)
	before := uitest.Baseline()
	tt.Press(point(el.LayoutBounds(), 1, 0.5), 0)
	tt.Release(point(el.LayoutBounds(), 1, 0.5))
	uitest.Cues(t, before)
}

func TestSliderArgs(t *testing.T) {
	const args = " needs a label, finite lo < hi, a value within and a finite step"
	seven, four := 0.7, 0.4
	inf, ran := math.Inf(1), 0
	for _, p := range []struct {
		want string
		view func()
	}{
		{`ValueSlider "x"` + args, func() { ValueSlider("x", num(0), 0, 1, ValueSliderOptions{Step: inf}) }},
		{`ValueSlider "x"` + args, func() { ValueSlider("x", num(0), -inf, 1, ValueSliderOptions{}) }},
		{`ValueSlider "x"` + args, func() { ValueSlider("x", nil, 0, 1, ValueSliderOptions{}) }},
		{`VerticalSlider "x"` + args, func() { VerticalSlider("x", num(0), 0, 1, VerticalSliderOptions{Step: math.NaN()}) }},
		{`VerticalSlider "x" needs a positive height`, func() { VerticalSlider("x", num(0), 0, 1, VerticalSliderOptions{Height: -4}) }},
		{`RangeSlider "x"` + args, func() { RangeSlider("x", num(0), num(1), 0, 1, inf, RangeSliderOptions{}) }},
		{`RangeSlider "x"` + args, func() { RangeSlider("x", num(0), num(1), 0, inf, 1, RangeSliderOptions{}) }},
		{`RangeSlider "x" needs both values and a step`, func() { RangeSlider("x", num(0), nil, 0, 1, 1, RangeSliderOptions{}) }},
		{`RangeSlider "x" needs low <= high, both on the step`, func() { RangeSlider("x", num(0), num(0.5), 0, 1, 0.3, RangeSliderOptions{}) }},
		{`RangeSlider "x" needs low <= high, both on the step`, func() { RangeSlider("x", num(0.2), num(seven-four), 0, 1, 0.1, RangeSliderOptions{}) }},
		{`RangeSlider "x" needs low <= high, both on the step`, func() { RangeSlider("x", num(80), num(10), 0, 100, 1, RangeSliderOptions{}) }},
		{`TickSlider "x"` + args, func() { TickSlider("x", num(0), 0, 1, inf, TickSliderOptions{}) }},
		{`TickSlider "x" needs a step dividing the range into at most 20`, func() { TickSlider("x", num(0), 0, 1, 0.3, TickSliderOptions{}) }},
		{`TickSlider "x" needs one label per tick`, func() { TickSlider("x", num(0), 0, 1, 1, TickSliderOptions{Labels: []string{"A"}}) }},
		{`Knob "x"` + args, func() { Knob("x", num(2), 0, 1, KnobOptions{}) }},
		{`NumberStepper "x"` + args, func() { NumberStepper("x", num(2), 0, 1, 1, NumberStepperOptions{}) }},
		{"NumberStepper needs a step", func() { NumberStepper("x", num(0), 0, 1, 0, NumberStepperOptions{}) }},
	} {
		ran++
		rejects(t, "choice: "+p.want, p.view)
	}
	if ran == 0 {
		t.Error("ran no case")
	}
	v, low := num(0), num(0)
	later(t, `choice: ValueSlider "x"`+args, func() { ValueSlider("x", v, 0, 1, ValueSliderOptions{}) }, func() { v.Set(2) })
	later(t, `choice: RangeSlider "x" needs low <= high, both on the step`,
		func() { RangeSlider("x", low, num(5), 0, 9, 1, RangeSliderOptions{}) }, func() { low.Set(6) })
}

func TestVerticalSlider(t *testing.T) {
	v := num(0)
	changes, changed := count()
	var el ui.Element
	tt := uitest.Open(t, uitest.Padded(func() {
		el = VerticalSlider("Level", v, 0, 10, VerticalSliderOptions{Step: 1}).OnChange(changed)
	}), 200, 240)
	r := el.LayoutBounds()
	if r.H != 160 {
		t.Fatalf("height %v, want 160", r.H)
	}
	if h := roomyHeight(t); h != 200 {
		t.Errorf("roomy height %v, want 200", h)
	}
	before := uitest.Baseline()
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H - 10}, 0)
	tt.MoveTo(point(r, 0.5, 0.5))
	tt.Release(point(r, 0.5, 0.5))
	if v.Peek() != 5 || *changes != 1 {
		t.Errorf("value %v, changes %d, want 5 at the middle", v.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Settles(t, tt, "VerticalSlider knob")
}

// roomyHeight is a VerticalSlider's height at a wider spacing.
func roomyHeight(t *testing.T) float32 {
	var el ui.Element
	uitest.Open(t, func() {
		th := *ui.LightTheme()
		th.Spacing = 5
		ui.Current().SetTheme(&th)
		ui.Column().Children(func() { el = VerticalSlider("Level", num(0), 0, 1, VerticalSliderOptions{}) })
	}, 200, 400)
	return el.LayoutBounds().H
}

func TestTickSlider(t *testing.T) {
	v := num(0)
	changes, changed := count()
	names := []string{"XS", "S", "M", "L", "XL"}
	tt := uitest.Open(t, uitest.Padded(func() {
		TickSlider("Size", v, 0, 4, 1, TickSliderOptions{Labels: names}).OnChange(changed)
	}), 360, 160)
	for _, name := range names {
		uitest.Find(t, tt, name)
	}
	before := uitest.Baseline()
	m := uitest.Find(t, tt, "M")
	tt.ClickAt(ui.Point{X: m.X + m.W/2, Y: m.Y - 22})
	if v.Peek() != 2 || *changes != 1 {
		t.Fatalf("value %v changes %d, want 2 and 1", v.Peek(), *changes)
	}
	tt.Key(0, ui.KeyRight)
	if v.Peek() != 3 {
		t.Errorf("arrow gave %v, want 3", v.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
	uitest.Settles(t, tt, "TickSlider label")
}

func TestRangeSlider(t *testing.T) {
	low, high := num(20), num(80)
	changes, changed := count()
	tt := uitest.Open(t, uitest.Padded(func() {
		RangeSlider("Price", low, high, 0, 100, 10, RangeSliderOptions{Format: "$%.0f"}).OnChange(changed)
	}), 360, 120)
	uitest.Find(t, tt, "$20")
	uitest.Find(t, tt, "$80")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 30 || *changes != 1 {
		t.Fatalf("low %v changes %d", low.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tick)
	uitest.Settles(t, tt, "RangeSlider digits")
	uitest.Find(t, tt, "$30")
}

func TestRangeSliderKnobsMeet(t *testing.T) {
	low, high := num(20), num(30)
	tt := uitest.Open(t, func() { RangeSlider("Price", low, high, 0, 95, 10, RangeSliderOptions{}) }, 360, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	if low.Peek() != 30 || high.Peek() != 90 {
		t.Errorf("low %v high %v, want 30 and 90", low.Peek(), high.Peek())
	}
}

func TestRangeSliderFineStep(t *testing.T) {
	low, high := num(10000), num(10001)
	tt := uitest.Open(t, func() { RangeSlider("Fine", low, high, 10000, 10001, 0.0001, RangeSliderOptions{Format: "%.4f"}) }, 360, 120)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	if low.Peek() != 10000.0002 {
		t.Errorf("low %v, want 10000.0002", low.Peek())
	}
}

func TestRangeSliderNeverCrosses(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	keys := []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown, ui.KeyTab}
	for _, g := range [][3]float64{{0, 1, 0.1}, {0.3, 2.05, 0.25}, {-2.5, 40, 7.5}, {10000, 10001, 0.0001}} {
		lo, hi, step := g[0], g[1], g[2]
		low, high := num(lo), num(lo+step)
		changes, changed := count()
		tt := uitest.Open(t, func() { RangeSlider("R", low, high, lo, hi, step, RangeSliderOptions{}).OnChange(changed) }, 360, 120)
		tt.Key(0, ui.KeyTab)
		for range 300 {
			tt.Key(0, keys[rng.IntN(len(keys))])
			if a, b := low.Peek(), high.Peek(); a > b || !onStep(a, lo, step) || !onStep(b, lo, step) {
				t.Fatalf("grid %v: low %v high %v", g, a, b)
			}
		}
		if *changes == 0 {
			t.Errorf("grid %v: no key moved a knob", g)
		}
	}
}

func TestDecimalTopReachable(t *testing.T) {
	ran := 0
	for _, p := range []struct {
		name string
		view func(v *ui.Signal[float64])
		top  bool
	}{
		{"ValueSlider", func(v *ui.Signal[float64]) { ValueSlider("Level", v, 0, 0.3, ValueSliderOptions{Step: 0.1}) }, false},
		{"TickSlider", func(v *ui.Signal[float64]) { TickSlider("Level", v, 0, 0.3, 0.1, TickSliderOptions{}) }, false},
		{"VerticalSlider", func(v *ui.Signal[float64]) {
			VerticalSlider("Level", v, 0, 0.3, VerticalSliderOptions{Step: 0.1})
		}, true},
		{"RangeSlider", func(v *ui.Signal[float64]) { RangeSlider("Level", num(0), v, 0, 0.3, 0.1, RangeSliderOptions{}) }, false},
	} {
		ran++
		v := num(0.1)
		tt := uitest.Open(t, uitest.Padded(func() { p.view(v) }), 320, 300)
		r := uitest.Find(t, tt, "Level")
		at := ui.Point{X: r.X + r.W - 1, Y: r.Y + r.H/2}
		if p.top {
			at = ui.Point{X: r.X + r.W/2, Y: r.Y + 1}
		}
		tt.Press(at, 0)
		tt.Release(at)
		if v.Peek() != 0.3 {
			t.Errorf("%s: the far end gave %v, want 0.3", p.name, v.Peek())
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// Every slider shows a value the app sets, in silence.
func TestSlidersFollowTheirValue(t *testing.T) {
	ran := 0
	for _, p := range []struct {
		name string
		view func(v *ui.Signal[float64], changed func())
	}{
		{"ValueSlider", func(v *ui.Signal[float64], f func()) { ValueSlider("L", v, 0, 10, ValueSliderOptions{}).OnChange(f) }},
		{"VerticalSlider", func(v *ui.Signal[float64], f func()) {
			VerticalSlider("L", v, 0, 10, VerticalSliderOptions{}).OnChange(f)
		}},
		{"TickSlider", func(v *ui.Signal[float64], f func()) { TickSlider("L", v, 0, 10, 1, TickSliderOptions{}).OnChange(f) }},
		{"RangeSlider", func(v *ui.Signal[float64], f func()) {
			RangeSlider("L", num(0), v, 0, 10, 1, RangeSliderOptions{}).OnChange(f)
		}},
		{"Knob", func(v *ui.Signal[float64], f func()) { Knob("L", v, 0, 10, KnobOptions{}).OnChange(f) }},
		{"NumberStepper", func(v *ui.Signal[float64], f func()) {
			NumberStepper("L", v, 0, 10, 1, NumberStepperOptions{}).OnChange(f)
		}},
	} {
		ran++
		v := num(2)
		changes, changed := count()
		tt := uitest.Open(t, uitest.Padded(func() { p.view(v, changed) }), 320, 260)
		before, old := uitest.Baseline(), tt.Image()
		v.Set(8)
		tt.Frame()
		uitest.Rests(t, tt, p.name)
		if n := differ(old, tt.Image()); n < 40 {
			t.Errorf("%s: a new value changes %d pixels", p.name, n)
		}
		if *changes != 0 {
			t.Errorf("%s: an app change ran OnChange", p.name)
		}
		uitest.Cues(t, before)
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// The knob sits at the value, mirrored right to left.
func TestRailKnobSitsAtTheValue(t *testing.T) {
	across := func(f float32) [2]float32 { return [2]float32{10 + 180*f, 10} }
	ran := 0
	for _, p := range []struct {
		name string
		rtl  bool
		view func(v *ui.Signal[float64]) ui.Element
		at   func(f float32) [2]float32
	}{
		{"ValueSlider", false, func(v *ui.Signal[float64]) ui.Element {
			return ValueSlider("L", v, 0, 10, ValueSliderOptions{}).Style(s.Width(200))
		}, across},
		{"ValueSlider right to left", true, func(v *ui.Signal[float64]) ui.Element {
			return ValueSlider("L", v, 0, 10, ValueSliderOptions{}).Style(s.Width(200))
		}, func(f float32) [2]float32 { return across(1 - f) }},
		{"TickSlider", false, func(v *ui.Signal[float64]) ui.Element {
			return TickSlider("L", v, 0, 10, 1, TickSliderOptions{}).Style(s.Width(200))
		}, across},
		{"VerticalSlider", false, func(v *ui.Signal[float64]) ui.Element {
			return VerticalSlider("L", v, 0, 10, VerticalSliderOptions{Height: 200})
		}, func(f float32) [2]float32 { return [2]float32{10, 190 - 180*f} }},
	} {
		ran++
		v := num(0)
		var el ui.Element
		tt := uitest.Open(t, func() {
			part := ui.Column().Style(s.Padding(20), s.Align(s.Start), s.Background(s.RGB(0, 0, 90)))
			if p.rtl {
				part.Direction(ui.RightToLeft)
			}
			part.Children(func() { el = p.view(v) })
		}, 260, 260)
		white := ui.LightTheme().AccentText
		knob := func(f float32) bool {
			r, d := el.LayoutBounds(), p.at(f)
			c := tt.Image().RGBAAt(int(r.X+d[0]), int(r.Y+d[1]))
			return s.RGBA(c.R, c.G, c.B, 1) == white
		}
		for _, f := range []float32{0, 0.3, 0.8, 1} {
			v.Set(math.Round(float64(f) * 10))
			tt.Frame()
			uitest.Rests(t, tt, p.name)
			for _, at := range []float32{0, 0.3, 0.8, 1} {
				if knob(at) != (at == f) {
					t.Errorf("%s at %v: a knob at %v is %v", p.name, f, at, knob(at))
				}
			}
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// Text on a knob or a tick shows whole.
func TestSliderTextsShowWhole(t *testing.T) {
	var plain ui.Element
	names := []string{"Tiny", "Medium", "Huge"}
	tt := uitest.Open(t, uitest.Padded(func() {
		ValueSlider("Volume", num(100), 0, 100, ValueSliderOptions{Format: "%.0f percent"})
		TickSlider("Size", num(0), 0, 2, 1, TickSliderOptions{Labels: names})
		plain = ui.Text("100 percent").Style(s.AlignSelf(s.Start))
	}), 400, 200)
	if err := tt.Hover("Volume"); err != nil {
		t.Fatal(err)
	}
	uitest.Rests(t, tt, "bubble")
	want := plain.LayoutBounds().W * 0.85
	if r := uitest.Find(t, tt, "100 percent"); r.W < want {
		t.Errorf("the bubble is %v wide, its text %v", r.W, want)
	}
	for _, name := range names {
		if r := uitest.Find(t, tt, name); r.W < 4*float32(len(name)) {
			t.Errorf("%s is cut to %v", name, r.W)
		}
	}
}
