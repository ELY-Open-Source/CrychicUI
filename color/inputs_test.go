package color

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPickerCuesOnClose(t *testing.T) {
	e := edit(t, s.RGB(200, 40, 40), func(v *ui.Signal[s.Color]) ui.Element { return Picker("Brand", v) })
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "Brand")
	uitest.Click(t, e.Tester, "Hex")
	e.retype("00FF00")
	e.Key(0, ui.KeyEnter)
	e.holds(t, green, 1)
	uitest.Cues(t, before)
	e.Key(0, ui.KeyEscape)
	uitest.Cues(t, before, sound.Select)
	uitest.Click(t, e.Tester, "Brand")
	e.Key(0, ui.KeyEscape)
	uitest.Cues(t, before, sound.Select)
	e.put(t, blue)
	if !e.HasText("#0000FF") {
		t.Errorf("after an outside change %q", e.Texts())
	}
	r := uitest.Find(t, e.Tester, "Brand")
	if got := ink(e.Tester, r.X+21, r.Center().Y); got != blue {
		t.Errorf("swatch %v, want blue", got)
	}
}

func TestPickerAnswersThePointer(t *testing.T) {
	e := edit(t, red, func(v *ui.Signal[s.Color]) ui.Element { return Picker("Brand", v) })
	r, th := uitest.Find(t, e.Tester, "Brand"), ui.LightTheme()
	edge := func() s.Color { return ink(e.Tester, r.X, r.Center().Y) }
	if !close(edge(), th.Border) {
		t.Errorf("edge at rest %v, want %v", edge(), th.Border)
	}
	e.MoveTo(r.Center())
	uitest.Settles(t, e.Tester, "hover")
	if !close(edge(), th.Accent) {
		t.Errorf("hovered edge %v, want %v", edge(), th.Accent)
	}
	uitest.Click(t, e.Tester, "Brand")
	e.MoveTo(ui.Point{X: 590, Y: 590})
	uitest.Settles(t, e.Tester, "opening")
	if !close(edge(), th.Accent) {
		t.Errorf("open edge %v, want %v", edge(), th.Accent)
	}
	if a, ok := e.AccessByRole(ui.RoleButton, "Brand"); !ok || !a.Expanded {
		t.Errorf("open but not told: %+v", a)
	}
}

func TestWellOpens(t *testing.T) {
	e := edit(t, s.RGB(10, 120, 200), func(v *ui.Signal[s.Color]) ui.Element { return Well("Accent", v) })
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "Accent")
	uitest.Cues(t, before, sound.Open)
	uitest.Click(t, e.Tester, "Hex")
	e.retype("00FF00")
	e.holds(t, green, 1)
	uitest.Rests(t, e.Tester, "Well")
	uitest.Click(t, e.Tester, "Accent")
	if e.HasText("Hex") {
		t.Error("a second click left the picker open")
	}
	uitest.Cues(t, before, sound.Open)
	e.put(t, blue)
	painted(t, e.Tester, "Accent", blue)
}

func TestHexField(t *testing.T) {
	e := edit(t, red, func(v *ui.Signal[s.Color]) ui.Element { return HexField("Hex color", v, HexFieldOptions{}) })
	const note = "Use #RGB, #RRGGBB or #RRGGBBAA"
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "Hex color")
	e.retype("#00ff0080")
	half := s.RGBA(0, 255, 0, 128.0/255)
	e.holds(t, half, 1)
	uitest.Cues(t, before, sound.Tick)
	if got := e.field(t, "Hex color"); got != "#00ff0080" {
		t.Errorf("typed text became %q", got)
	}
	e.retype("#zz")
	e.holds(t, half, 1)
	if !e.HasText(note) {
		t.Errorf("bad hex: texts %q", e.Texts())
	}
	e.put(t, blue)
	if got := e.field(t, "Hex color"); got != "#0000FF" || e.HasText(note) {
		t.Errorf("after an outside change %q, texts %q", got, e.Texts())
	}
	painted(t, e.Tester, "#0000FF", blue)
	e.retype("#00F")
	e.holds(t, blue, 1)
}

func TestRGBFields(t *testing.T) {
	e := edit(t, s.RGBA(10, 20, 30, 0.5), func(v *ui.Signal[s.Color]) ui.Element { return RGBFields("Color", v, RGBFieldsOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "R")
	e.Key(0, ui.KeyUp)
	e.holds(t, s.RGBA(11, 20, 30, 0.5), 1)
	uitest.Cues(t, before, sound.Tick)
	e.put(t, s.RGB(1, 2, 250))
	for name, want := range map[string]string{"R": "1", "G": "2", "B": "250"} {
		if got := e.field(t, name); got != want {
			t.Errorf("%s holds %q, want %q", name, got, want)
		}
	}
	painted(t, e.Tester, "#0102FA", s.RGB(1, 2, 250))
}

func TestHSLFieldsKeepHue(t *testing.T) {
	e := edit(t, s.RGB(0, 128, 255), func(v *ui.Signal[s.Color]) ui.Element { return HSLFields("Color", v, HSLFieldsOptions{}) })
	uitest.Click(t, e.Tester, "S")
	e.retype("0")
	if v := e.value.Peek(); v.R != v.G || v.G != v.B || e.edits != 1 {
		t.Fatalf("saturation 0 is not gray: %v after %d edits", v, e.edits)
	}
	e.retype("100")
	if h, _, _ := hsl(e.value.Peek()); math.Abs(h-210) > 2 {
		t.Errorf("hue lost through gray: %v (hue %v)", e.value.Peek(), h)
	}
	e.put(t, green)
	if h, sat, l := e.field(t, "H"), e.field(t, "S"), e.field(t, "L"); h != "120" || l != "50" {
		t.Errorf("green reads %s %s %s", h, sat, l)
	}
	e.put(t, s.RGB(128, 128, 128))
	edits := e.edits
	uitest.Click(t, e.Tester, "H")
	e.Key(0, ui.KeyUp)
	e.holds(t, s.RGB(128, 128, 128), edits)
	if got := e.field(t, "H"); got != "1" {
		t.Errorf("the hue of gray went to %q, want 1", got)
	}
}

func TestFieldsKeepAnOutsideColor(t *testing.T) {
	for name, view := range map[string]func(v *ui.Signal[s.Color]) ui.Element{
		"RGB":   func(v *ui.Signal[s.Color]) ui.Element { return RGBFields("Color", v, RGBFieldsOptions{}) },
		"HSL":   func(v *ui.Signal[s.Color]) ui.Element { return HSLFields("Color", v, HSLFieldsOptions{}) },
		"Oklch": func(v *ui.Signal[s.Color]) ui.Element { return OklchFields("Color", v, OklchFieldsOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			before := uitest.Baseline()
			first := s.RGB(13, 57, 201)
			e := edit(t, first, view)
			e.holds(t, first, 0)
			for _, v := range []s.Color{s.RGB(0, 128, 255), s.RGBA(201, 33, 87, 0.4), s.RGB(7, 11, 5), s.RGB(255, 254, 1)} {
				e.put(t, v)
				if v.A == 255 {
					painted(t, e.Tester, hexOf(v), v)
				}
			}
			uitest.Cues(t, before)
		})
	}
}

func TestOklchFieldsGamut(t *testing.T) {
	e := edit(t, s.RGB(0, 128, 255), func(v *ui.Signal[s.Color]) ui.Element { return OklchFields("Color", v, OklchFieldsOptions{}) })
	note := "Outside sRGB; most screens show the nearest color"
	if e.HasText(note) {
		t.Fatal("an sRGB color shows the gamut note")
	}
	uitest.Click(t, e.Tester, "C")
	e.retype("0.37")
	if !e.HasText(note) || e.edits != 1 {
		t.Errorf("chroma 0.37 shows no note after %d edits: %q", e.edits, e.Texts())
	}
	uitest.Settles(t, e.Tester, "note")
	e.put(t, white)
	if e.HasText(note) {
		t.Error("white shows the gamut note")
	}
	if got := e.field(t, "L"); got != "100" {
		t.Errorf("white has lightness %q", got)
	}
}

func TestSwatchGrid(t *testing.T) {
	colors := []s.Color{red, green, blue, red}
	e := edit(t, red, func(v *ui.Signal[s.Color]) ui.Element {
		return SwatchGrid("Swatches", colors, v, SwatchGridOptions{Names: []string{"Red", "Green", "Blue", "Again"}})
	})
	ring := func(name string) s.Color {
		r := uitest.Find(t, e.Tester, name)
		return ink(e.Tester, r.X, r.Center().Y)
	}
	accent := ui.LightTheme().Accent
	if !close(ring("Red"), accent) || close(ring("Again"), accent) {
		t.Errorf("repeated red rings %v and %v, want the first alone", ring("Red"), ring("Again"))
	}
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "Green")
	e.holds(t, green, 1)
	uitest.Cues(t, before, sound.Select)
	uitest.Click(t, e.Tester, "Green")
	e.holds(t, green, 1)
	uitest.Cues(t, before, sound.Select)
	e.Key(0, ui.KeyRight)
	e.holds(t, blue, 2)
	e.put(t, red)
	uitest.Click(t, e.Tester, "Again")
	uitest.Rests(t, e.Tester, "a repeated color")
	e.holds(t, red, 2)
	if !e.Checked("Red") || !close(ring("Red"), accent) || close(ring("Again"), accent) {
		t.Errorf("after a click on the repeat red rings %v, the repeat %v", ring("Red"), ring("Again"))
	}
	e.put(t, green)
	if !e.Checked("Green") || !close(ring("Green"), accent) || close(ring("Blue"), accent) {
		t.Errorf("after an outside change green rings %v, blue %v", ring("Green"), ring("Blue"))
	}
}

func TestRecentColors(t *testing.T) {
	colors := ui.NewSignalFunc([]s.Color{red, blue, red}, nil)
	e := edit(t, red, func(v *ui.Signal[s.Color]) ui.Element {
		return RecentColors("Recent", colors, v, RecentColorsOptions{Max: 4})
	})
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, "#0000FF")
	e.holds(t, blue, 1)
	uitest.Cues(t, before, sound.Select)
	first := uitest.Find(t, e.Tester, "#FF0000")
	colors.Set(append([]s.Color{s.RGB(0, 200, 0)}, colors.Peek()...))
	e.Frame()
	if r := uitest.Find(t, e.Tester, "#00C800"); r.X >= first.X {
		t.Errorf("the new color starts at %v, want left of %v", r.X, first.X)
	}
	uitest.Settles(t, e.Tester, "the new color")
	if r := uitest.Find(t, e.Tester, "#00C800"); r.X != first.X {
		t.Errorf("the new color rests at %v, want %v", r.X, first.X)
	}
	e.put(t, s.RGB(0, 200, 0))
	r := uitest.Find(t, e.Tester, "#00C800")
	if got := ink(e.Tester, r.X, r.Center().Y); !close(got, ui.LightTheme().Accent) {
		t.Errorf("the chosen color's ring %v", got)
	}
	colors.Set(append([]s.Color{white}, colors.Peek()...))
	e.Frame()
	uitest.Settles(t, e.Tester, "a fifth color")
	buttons := 0
	for _, a := range e.AccessAll() {
		if a.Role == ui.RoleButton {
			buttons++
		}
	}
	if buttons != 4 {
		t.Errorf("%d colors shown, want 4", buttons)
	}
	colors.Set(nil)
	e.Frame()
	uitest.Settles(t, e.Tester, "emptying")
	if !e.HasText("No recent colors") {
		t.Errorf("empty %q", e.Texts())
	}
}

func TestHarmony(t *testing.T) {
	turned := func(c s.Color) s.Color {
		l, ch, h := oklch(c)
		return s.Oklch(float32(l), float32(ch), float32(h+180)).SRGB()
	}
	base := ui.NewSignal(s.RGB(220, 40, 40))
	e := edit(t, base.Peek(), func(v *ui.Signal[s.Color]) ui.Element { return Harmony("Harmony", base, v, HarmonyOptions{}) })
	comp := turned(base.Peek())
	before := uitest.Baseline()
	uitest.Click(t, e.Tester, hexOf(comp))
	e.holds(t, comp, 1)
	uitest.Cues(t, before, sound.Select)
	_, _, h := oklch(base.Peek())
	if _, ch2, h2 := oklch(comp); math.Abs(math.Mod(h2-h+360, 360)-180) > 6 || ch2 < 0.05 {
		t.Errorf("complement hue %v from %v", h2, h)
	}
	uitest.Click(t, e.Tester, hexOf(comp))
	e.holds(t, comp, 1)
	base.Set(s.RGB(40, 90, 200))
	e.Frame()
	uitest.Rests(t, e.Tester, "a new base")
	next := turned(base.Peek())
	painted(t, e.Tester, hexOf(next), next)
	e.put(t, next)
	r := uitest.Find(t, e.Tester, hexOf(next))
	if got := ink(e.Tester, r.X, r.Center().Y); !close(got, ui.LightTheme().Accent) {
		t.Errorf("the chosen color's ring %v", got)
	}
}
