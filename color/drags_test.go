package color

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHueRing(t *testing.T) {
	hue, edits := ui.NewSignal(0.0), 0
	tt := uitest.Open(t, uitest.Padded(func() { HueRing("Hue", hue).OnChange(func() { edits++ }) }), 300, 300)
	uitest.Settles(t, tt, "arrival")
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	keys(tt, 16, ui.KeyRight)
	if hue.Peek() != 16 || edits != 16 {
		t.Errorf("keys: hue %v after %d edits", hue.Peek(), edits)
	}
	uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 16)...)
	r := uitest.Find(t, tt, "Hue")
	p := ui.Point{X: r.X + r.W - 6, Y: r.Center().Y}
	tap(tt, p)
	if math.Abs(hue.Peek()-90) > 3 || edits != 17 {
		t.Errorf("press at the right: hue %v after %d edits", hue.Peek(), edits)
	}
	hue.Set(240)
	tt.Frame()
	uitest.Rests(t, tt, "outside change")
	if at := r.Center(); edits != 17 || !close(ink(tt, at.X, at.Y), blue) {
		t.Errorf("hue 240 shows %v after %d edits", ink(tt, at.X, at.Y), edits)
	}
	if a, ok := tt.AccessByRole(ui.RoleSlider, "Hue"); !ok || a.Now != 240 {
		t.Errorf("hue 240 is told as %+v", a)
	}
}

func shadePad(v *ui.Signal[s.Color]) ui.Element { return ShadePad("Shade", v) }

func TestShadePadKeepsHue(t *testing.T) {
	e := edit(t, fromHSV(200, 0.5, 0.5, 255), shadePad)
	r := uitest.Find(t, e.Tester, "Shade")
	before := uitest.Baseline()
	tap(e.Tester, within(r, 0.999, 0.001))
	if _, sat, v := hsv(e.value.Peek()); sat < 0.98 || v < 0.98 {
		t.Errorf("top right: %v", e.value.Peek())
	}
	tap(e.Tester, within(r, 0.001, 0.999))
	tap(e.Tester, within(r, 0.5, 0.5))
	if h, _, _ := hsv(e.value.Peek()); math.Abs(h-200) > 3 || e.edits != 3 {
		t.Errorf("hue after black: %v (%v) after %d edits", h, e.value.Peek(), e.edits)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
}

func TestShadePadHueHolds(t *testing.T) {
	e := edit(t, s.RGB(0, 170, 255), shadePad)
	r := uitest.Find(t, e.Tester, "Shade")
	h0, _, _ := hsv(e.value.Peek())
	tap(e.Tester, within(r, 0.01, 0.5))
	tap(e.Tester, within(r, 0.8, 0.5))
	if h, _, _ := hsv(e.value.Peek()); math.Abs(h-h0) > 1.5 {
		t.Errorf("hue drifted from %v to %v", h0, h)
	}
	before := uitest.Baseline()
	e.Key(0, ui.KeyTab)
	e.Key(0, ui.KeyRight)
	uitest.Cues(t, before, sound.Tick)
	e.put(t, black)
	at := within(r, 0.98, 0.1)
	if h, _, _ := hsv(ink(e.Tester, at.X, at.Y)); math.Abs(h-h0) > 3 {
		t.Errorf("black from outside turned the pad to hue %v from %v", h, h0)
	}
	edits := e.edits
	tap(e.Tester, within(r, 0.5, 0.999))
	e.holds(t, black, edits)
	if got := e.now(t, "Shade"); math.Abs(got-50) > 1 {
		t.Errorf("the middle of the black edge is told as %v, want 50", got)
	}
	e.put(t, red)
	if h, _, _ := hsv(ink(e.Tester, at.X, at.Y)); h > 3 && h < 357 {
		t.Errorf("red from outside shows hue %v", h)
	}
}

func alphaSlider(v *ui.Signal[s.Color]) ui.Element { return AlphaSlider("Opacity", v) }

func TestAlphaSlider(t *testing.T) {
	e := edit(t, s.RGB(20, 40, 60), alphaSlider)
	before := uitest.Baseline()
	e.Key(0, ui.KeyTab)
	keys(e.Tester, 10, ui.KeyLeft)
	if v := e.value.Peek(); v.A < 229 || v.A > 231 || v.R != 20 || e.edits != 10 {
		t.Errorf("value %v after %d edits", v, e.edits)
	}
	uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 10)...)
	r := uitest.Find(t, e.Tester, "Opacity")
	knob := func(at float32) s.Color { return ink(e.Tester, r.X+12+(r.W-24)*at, r.Center().Y) }
	e.put(t, s.RGBA(20, 40, 60, 0.75))
	if back := ui.LightTheme().Background; !close(knob(0.75), back) || close(knob(0.9), back) {
		t.Errorf("knob %v at 75%%, %v at 90%%", knob(0.75), knob(0.9))
	}
	e.put(t, s.RGBA(0, 0, 255, 0.75))
	if got := knob(0.9); got.B < 250 || got.R > 60 {
		t.Errorf("a blue track shows %v near its opaque end", got)
	}
	mid := r.Center()
	e.Press(mid, 0)
	e.MoveTo(ui.Point{X: mid.X + 0.1, Y: mid.Y})
	e.Release(mid)
	e.holds(t, s.RGBA(0, 0, 255, 0.5), 11)
}

func TestRightToLeft(t *testing.T) {
	colors := []s.Color{red, green, blue}
	picked := ui.NewSignal(black)
	e := edit(t, s.RGB(20, 40, 60), func(v *ui.Signal[s.Color]) ui.Element {
		Eyedropper("Strip", colors, picked)
		return AlphaSlider("Opacity", v)
	})
	e.SetDirection(ui.RightToLeft)
	e.Frame()
	uitest.Rests(t, e.Tester, "turning")
	r := uitest.Find(t, e.Tester, "Opacity")
	mid := r.Center().Y
	if left, right := ink(e.Tester, r.X+40, mid), ink(e.Tester, r.X+r.W-16, mid); luminance(left) > 0.1 || luminance(right) < 0.4 {
		t.Errorf("track %v at the left, %v at the right, want opaque at the left", left, right)
	}
	tap(e.Tester, ui.Point{X: r.X + 12 + (r.W-24)/4, Y: mid})
	if a := e.value.Peek().A; a < 189 || a > 193 {
		t.Errorf("a press a quarter from the left gives alpha %v", a)
	}
	if err := e.Focus("Strip"); err != nil {
		t.Fatal(err)
	}
	keys(e.Tester, 2, ui.KeyLeft)
	e.Key(0, ui.KeyEnter)
	if picked.Peek() != blue {
		t.Errorf("two steps on picked %v", picked.Peek())
	}
}

func TestGradientEditor(t *testing.T) {
	stops, edits := ui.NewSignalFunc([]ui.GradientStop{{Color: red, At: 0}, {Color: blue, At: 1}}, nil), 0
	tt := uitest.Open(t, uitest.Padded(func() {
		GradientEditor("Fill", stops, GradientEditorOptions{}).OnChange(func() { edits++ })
	}), 500, 200)
	before := uitest.Baseline()
	a, _ := tt.AccessByRole(ui.RoleButton, "Fill")
	bar := a.Bounds
	tt.ClickAt(bar.Center())
	if all := stops.Peek(); len(all) != 3 || math.Abs(float64(all[2].At-0.5)) > 0.02 || edits != 1 {
		t.Fatalf("stops %v after %d edits", all, edits)
	}
	uitest.Cues(t, before, sound.Pop)
	uitest.Rests(t, tt, "the new stop")
	h := uitest.Find(t, tt, "Stop at 0%").Center()
	tt.Press(h, 0)
	for i := 1; i <= 8; i++ {
		tt.MoveTo(ui.Point{X: h.X + bar.W/4*float32(i)/8, Y: h.Y})
		tt.Advance(16 * time.Millisecond)
		name := fmt.Sprintf("Stop at %.0f%%", stops.Peek()[0].At*100)
		if at := uitest.Find(t, tt, name).Center().X; math.Abs(float64(at-h.X-bar.W/4*float32(i)/8)) > 1 {
			t.Errorf("step %d: the handle is at %v, off the pointer", i, at)
		}
	}
	tt.Release(ui.Point{X: h.X + bar.W/4, Y: h.Y})
	if at := stops.Peek()[0].At; math.Abs(float64(at-0.25)) > 0.005 || edits != 9 {
		t.Errorf("dragged stop at %v after %d edits", at, edits)
	}
	uitest.Cues(t, before, sound.Pop, sound.Drop)
	tt.Key(0, ui.KeyRight)
	if at := stops.Peek()[0].At; at != 0.26 || edits != 10 {
		t.Errorf("a key moved the stop to %v after %d edits", at, edits)
	}
	uitest.Cues(t, before, sound.Pop, sound.Drop, sound.Drop)
	stops.Set([]ui.GradientStop{{Color: green, At: 0.1}, {Color: green, At: 0.9}})
	tt.Frame()
	uitest.Rests(t, tt, "outside change")
	uitest.Find(t, tt, "Stop at 90%")
	if at := bar.Center(); edits != 10 || !close(ink(tt, at.X, at.Y), green) {
		t.Errorf("green stops show %v after %d edits", ink(tt, at.X, at.Y), edits)
	}
	stops.Set([]ui.GradientStop{{Color: red}, {Color: blue, At: 1}})
	tt.Frame()
	if err := tt.Focus("Stop at 100%"); err != nil {
		t.Fatal(err)
	}
	keys(tt, 3, ui.KeyRight)
	if edits != 10 {
		t.Errorf("a stop at its end moved: %d edits", edits)
	}
}

func TestEyedropper(t *testing.T) {
	colors := ui.NewSignalFunc([]s.Color{red, green, blue, black}, nil)
	e := edit(t, white, func(v *ui.Signal[s.Color]) ui.Element { return Eyedropper("Strip", colors, v) })
	r := uitest.Find(t, e.Tester, "Strip")
	frame := func() s.Color { return ink(e.Tester, r.X+r.W/2+2, r.Center().Y) }
	e.MoveTo(within(r, 0.6, 0.5))
	if got := frame(); got != white {
		t.Errorf("the pointed cell's frame is %v", got)
	}
	e.MoveTo(ui.Point{X: r.X, Y: r.Y + r.H + 60})
	if got := frame(); got != blue {
		t.Errorf("the frame stays as %v", got)
	}
	before := uitest.Baseline()
	e.ClickAt(within(r, 0.6, 0.5))
	e.holds(t, blue, 1)
	uitest.Cues(t, before, sound.Pop)
	uitest.Rests(t, e.Tester, "the loupe")
	loupe := ui.Point{X: r.X + 256 + 12 + 24, Y: r.Center().Y}
	chip := ui.Point{X: loupe.X + 24 + 12 + 12, Y: loupe.Y}
	if got := ink(e.Tester, loupe.X, loupe.Y); got != blue {
		t.Errorf("loupe %v over blue", got)
	}
	e.MoveTo(within(r, 0.1, 0.5))
	uitest.Rests(t, e.Tester, "the loupe")
	if got := ink(e.Tester, loupe.X, loupe.Y); got != red {
		t.Errorf("loupe %v over red", got)
	}
	e.ClickAt(within(r, 0.6, 0.5))
	e.holds(t, blue, 1)
	e.put(t, green)
	if got := ink(e.Tester, chip.X, chip.Y); got != green {
		t.Errorf("chosen chip %v, want green", got)
	}
	e.MoveTo(within(r, 0.99, 0.5))
	e.MoveTo(ui.Point{X: r.X, Y: r.Y + r.H + 60})
	colors.Set([]s.Color{red})
	e.Frame()
	if at := within(r, 0.6, 0.5); ink(e.Tester, at.X, at.Y) != red {
		t.Errorf("the strip shows %v, want red alone", ink(e.Tester, at.X, at.Y))
	}
	e.Key(0, ui.KeyEnter)
	e.holds(t, red, 2)
}

func TestEyedropperDraggedOff(t *testing.T) {
	e := edit(t, white, func(v *ui.Signal[s.Color]) ui.Element { return Eyedropper("Strip", []s.Color{red, green, blue}, v) })
	r := uitest.Find(t, e.Tester, "Strip")
	for _, off := range []ui.Point{{X: r.X + r.W + 100, Y: r.Center().Y}, {X: r.X + r.W - 5, Y: r.Y + r.H + 60}} {
		e.put(t, white)
		was := e.edits
		e.Press(within(r, 0.1, 0.5), 0)
		e.MoveTo(off)
		e.Release(off)
		e.holds(t, white, was)
		e.Key(0, ui.KeyEnter)
		e.holds(t, red, was+1)
	}
}

// outside fails when anything is painted outside name's box.
func outside(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	r := uitest.Find(t, tt, name)
	img := tt.Image()
	bg := img.RGBAAt(0, 0)
	for y := int(r.Y) - 3; y < int(r.Y+r.H)+3; y++ {
		for _, x := range []int{int(r.X) - 2, int(r.X) - 1, int(r.X + r.W), int(r.X+r.W) + 1} {
			if img.RGBAAt(x, y) != bg {
				t.Errorf("%s paints outside its box at %d,%d", name, x, y)
				return
			}
		}
	}
}

func TestPaintStaysInside(t *testing.T) {
	show := func(view func()) *ui.Tester {
		tt := uitest.Open(t, uitest.Padded(view), 500, 300)
		uitest.Rests(t, tt, "arrival")
		return tt
	}
	outside(t, show(func() { HueRing("Hue", ui.NewSignal(90.0)) }), "Hue")
	outside(t, show(func() { AlphaSlider("Opacity", ui.NewSignal(s.RGB(20, 40, 60))) }), "Opacity")
	outside(t, show(func() { ShadePad("Shade", ui.NewSignal(red)) }), "Shade")
	tg := show(func() {
		GradientEditor("Fill", ui.NewSignalFunc([]ui.GradientStop{{Color: red}, {Color: blue, At: 1}}, nil), GradientEditorOptions{})
	})
	root, first, last := uitest.Find(t, tg, "Fill"), uitest.Find(t, tg, "Stop at 0%"), uitest.Find(t, tg, "Stop at 100%")
	if first.X < root.X-1 || last.X+last.W > root.X+root.W+first.W+1 {
		t.Errorf("handles %v and %v hang outside the bar %v", first, last, root)
	}
}
