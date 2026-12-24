package color

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func shades(base s.Color, n int) []string {
	_, ch, h := oklch(base)
	var all []string
	for i := range n {
		all = append(all, hexOf(s.Oklch(float32(0.95-0.7*float64(i)/float64(n-1)), float32(ch), float32(h)).SRGB()))
	}
	return all
}

func TestPaletteGrowsLightToDark(t *testing.T) {
	base := ui.NewSignal(s.RGB(40, 110, 220))
	tt := uitest.Open(t, func() { Palette(base, PaletteOptions{Steps: 5}) }, 600, 120)
	list := shades(base.Peek(), 5)
	if small := uitest.Find(t, tt, list[0]); small.W >= 36 {
		t.Errorf("a step starts %v wide, want under 36", small.W)
	}
	uitest.Settles(t, tt, "Palette")
	first, last := uitest.Find(t, tt, list[0]), uitest.Find(t, tt, list[4])
	if first.X >= last.X || first.W != 36 {
		t.Errorf("light at %v, dark at %v", first, last)
	}
	if a, _ := parseHex(list[0]); luminance(a) < 0.7 {
		t.Errorf("lightest %s is dark", list[0])
	}
	base.Set(s.RGB(200, 40, 40))
	tt.Frame()
	uitest.Settles(t, tt, "a new base")
	for _, name := range shades(base.Peek(), 5) {
		want, _ := parseHex(name)
		painted(t, tt, name, want)
	}
}

func TestContrastMarks(t *testing.T) {
	fg, bg := ui.NewSignal(s.RGB(118, 118, 118)), ui.NewSignal(white)
	tt := uitest.Open(t, func() { Contrast(fg, bg, ContrastOptions{}) }, 500, 200)
	if !tt.HasText("4.54:1") {
		t.Fatalf("texts %q", tt.Texts())
	}
	uitest.Find(t, tt, "AA passes")
	uitest.Find(t, tt, "AAA fails")
	fg.Set(black)
	tt.Frame()
	uitest.Settles(t, tt, "Contrast")
	if !tt.HasText("21.00:1") {
		t.Errorf("black on white %q", tt.Texts())
	}
	uitest.Find(t, tt, "AAA passes")
	fg.Set(blue)
	tt.Frame()
	uitest.Rests(t, tt, "a new ink")
	found := false
	for x := range 80 {
		for y := range 56 {
			found = found || close(ink(tt, float32(x), float32(y)), blue)
		}
	}
	if !found {
		t.Error("the sample is not in the new ink")
	}
	fg.Set(black)
	bg.Set(s.RGB(40, 40, 40))
	tt.Frame()
	uitest.Rests(t, tt, "a new background")
	uitest.Find(t, tt, "AA fails")
	if got := ink(tt, 6, 28); !close(got, bg.Peek()) {
		t.Errorf("card %v, want %v", got, bg.Peek())
	}
}

func TestColorNameNearest(t *testing.T) {
	names := []NamedColor{{"Red", red}, {"Green", s.RGB(0, 128, 0)}, {"Blue", blue}}
	value := ui.NewSignal(s.RGB(240, 20, 30))
	tt := uitest.Open(t, func() { ColorName(value, names) }, 400, 100)
	if !tt.HasText("Red") {
		t.Fatalf("texts %q", tt.Texts())
	}
	value.Set(s.RGB(20, 150, 40))
	tt.Frame()
	if !tt.HasText("Green") || !tt.HasText("#149628") {
		t.Errorf("after change %q", tt.Texts())
	}
	uitest.Settles(t, tt, "the new name")
	painted(t, tt, "#149628", value.Peek())
}

func TestBeforeAfter(t *testing.T) {
	before, after := ui.NewSignal(red), ui.NewSignal(blue)
	tt := uitest.Open(t, func() { BeforeAfter(before, after, BeforeAfterOptions{}) }, 400, 200)
	uitest.Settles(t, tt, "BeforeAfter")
	if !tt.HasText("Before") || !tt.HasText("#FF0000") || !tt.HasText("#0000FF") {
		t.Fatalf("texts %q", tt.Texts())
	}
	after.Set(s.RGB(0, 200, 0))
	tt.Frame()
	if !tt.HasText("#00C800") {
		t.Errorf("after the change %q", tt.Texts())
	}
	uitest.Settles(t, tt, "after")
	before.Set(green)
	tt.Frame()
	uitest.Settles(t, tt, "before")
	if left, right := ink(tt, 32, 32), ink(tt, 32+64+12+16+12, 32); left != green || right != after.Peek() {
		t.Errorf("swatches %v and %v", left, right)
	}
}

func TestThemePreviewFollowsTheme(t *testing.T) {
	th := ui.NewSignal(ui.LightTheme())
	tt := uitest.Open(t, func() { ThemePreview("Preview", th) }, 400, 300)
	r := uitest.Find(t, tt, "Preview")
	corner := func() s.Color { return ink(tt, r.X+r.W-8, r.Y+r.H-8) }
	if !close(corner(), th.Peek().Background) {
		t.Fatalf("light corner %v, want %v", corner(), th.Peek().Background)
	}
	if title := ink(tt, r.X+125, r.Y+64); !close(title, th.Peek().Text) {
		t.Errorf("title %v, want %v in the middle", title, th.Peek().Text)
	}
	th.Set(ui.DarkTheme())
	tt.Frame()
	uitest.Settles(t, tt, "ThemePreview")
	if !close(corner(), th.Peek().Background) {
		t.Errorf("dark corner %v, want %v", corner(), th.Peek().Background)
	}
	uitest.Panics(t, "color: ThemePreview needs a label and a theme", func() { th.Set(nil) })
}

func TestColorBlindRows(t *testing.T) {
	colors := ui.NewSignalFunc([]s.Color{red}, nil)
	tt := uitest.Open(t, func() { ColorBlind(colors, ColorBlindOptions{}) }, 500, 300)
	uitest.Settles(t, tt, "ColorBlind")
	for _, col := range []s.Color{red, s.RGB(0, 160, 0)} {
		colors.Set([]s.Color{col, blue})
		tt.Frame()
		uitest.Rests(t, tt, "new colors")
		painted(t, tt, hexOf(col), col)
		for k, name := range []string{"Protan", "Deutan", "Tritan"} {
			uitest.Find(t, tt, name)
			painted(t, tt, hexOf(seen(col, k)), seen(col, k))
			uitest.Find(t, tt, hexOf(seen(blue, k)))
		}
	}
	if hexOf(seen(red, 0)) == hexOf(red) {
		t.Error("protan red looks unchanged")
	}
	uitest.Panics(t, "color: ColorBlind needs colors", func() { colors.Set(nil) })
}

func TestSwatchFollowsTheTheme(t *testing.T) {
	tt := uitest.Open(t, func() { ColorName(s.Palette.Accent, []NamedColor{{"Accent", s.Palette.Accent}, {"Red", red}}) }, 300, 100)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		tt.Frame()
		uitest.Rests(t, tt, "the theme")
		th := ui.LightTheme()
		if dark {
			th = ui.DarkTheme()
		}
		if !tt.HasText("Accent") {
			t.Errorf("dark %v: %q", dark, tt.Texts())
		}
		painted(t, tt, hexOf(th.Accent), th.Accent)
	}
}

func TestMetricsFollowAnotherSpacing(t *testing.T) {
	value, hue := ui.NewSignal(s.RGB(0, 0, 0)), ui.NewSignal(0.0)
	stops := ui.NewSignalFunc([]ui.GradientStop{{Color: red}, {Color: blue, At: 1}}, nil)
	list := []s.Color{red, green, blue}
	var c *ui.Context
	tt := uitest.Open(t, uitest.Padded(func() {
		c = ui.Current()
		ShadePad("Shade", value)
		HueRing("Hue", hue)
		SwatchGrid("Grid", list, value, SwatchGridOptions{Columns: 2})
		GradientEditor("Fill", stops, GradientEditorOptions{})
		HexField("Code", value, HexFieldOptions{})
	}), 700, 1100)
	for _, spacing := range []float32{4, 6} {
		th := *ui.LightTheme()
		th.Spacing = spacing
		c.SetTheme(&th)
		tt.Advance(2 * time.Second)
		width := func(name string, units float32) ui.Rect {
			r := uitest.Find(t, tt, name)
			if r.W != units*spacing {
				t.Errorf("spacing %v: %q is %v wide, want %v", spacing, name, r.W, units*spacing)
			}
			return r
		}
		pad, ring := width("Shade", 48), width("Hue", 36)
		tap(tt, within(pad, 0.5, 0.5))
		if _, sat, v := hsv(value.Peek()); sat < 0.48 || sat > 0.52 || v < 0.48 || v > 0.52 {
			t.Errorf("spacing %v: the middle of the pad is %v", spacing, value.Peek())
		}
		tap(tt, within(ring, 0.95, 0.5))
		if h := hue.Peek(); h < 88 || h > 92 {
			t.Errorf("spacing %v: the right of the ring is %v", spacing, h)
		}
		hue.Set(0)
		value.Set(black)
		a, b, below := width("#FF0000", 8), width("#00FF00", 8), width("#0000FF", 8)
		if b.X-a.X != 9.5*spacing || below.X != a.X || below.Y-a.Y != 9.5*spacing {
			t.Errorf("spacing %v: swatches at %v, %v and %v", spacing, a, b, below)
		}
		if first, last := width("Stop at 0%", 5), width("Stop at 100%", 5); last.X-first.X != 72*spacing {
			t.Errorf("spacing %v: stops at %v and %v", spacing, first, last)
		}
		if field, ok := tt.AccessByRole(ui.RoleTextField, "Code"); !ok || field.Bounds.W != 36*spacing {
			t.Errorf("spacing %v: hex field %v", spacing, field.Bounds)
		}
	}
}
