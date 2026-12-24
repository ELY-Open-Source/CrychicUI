package color

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBadInputPanics(t *testing.T) {
	v, hue := ui.NewSignal(red), ui.NewSignal(0.0)
	list, two := []s.Color{red}, ui.NewSignalFunc([]ui.GradientStop{{}, {At: 1}}, nil)
	var noColor *ui.Signal[s.Color]
	var noColors func() []s.Color
	ran := 0
	for want, views := range map[string][]func(){
		"color: Picker needs a label and a color":      {func() { Picker("", v) }, func() { Picker("x", nil) }},
		"color: Well needs a label and a color":        {func() { Well("", v) }, func() { Well("x", nil) }},
		"color: ShadePad needs a label and a color":    {func() { ShadePad("", v) }, func() { ShadePad("x", nil) }},
		"color: AlphaSlider needs a label and a color": {func() { AlphaSlider("", v) }, func() { AlphaSlider("x", nil) }},
		"color: HexField needs a label and a color": {func() { HexField("", v, HexFieldOptions{}) },
			func() { HexField("x", nil, HexFieldOptions{}) }},
		"color: RGBFields needs a label and a color": {func() { RGBFields("", v, RGBFieldsOptions{}) },
			func() { RGBFields("x", nil, RGBFieldsOptions{}) }},
		"color: HSLFields needs a label and a color": {func() { HSLFields("", v, HSLFieldsOptions{}) },
			func() { HSLFields("x", nil, HSLFieldsOptions{}) }},
		"color: OklchFields needs a label and a color": {func() { OklchFields("", v, OklchFieldsOptions{}) },
			func() { OklchFields("x", nil, OklchFieldsOptions{}) }},
		"color: Harmony needs a label and a color": {func() { Harmony("", red, v, HarmonyOptions{}) },
			func() { Harmony("x", red, nil, HarmonyOptions{}) }},
		`color: Harmony "x" requires non-nil base`: {func() { Harmony("x", noColor, v, HarmonyOptions{}) }},
		`color: HueRing "x" needs a hue from 0 to 360`: {func() { HueRing("x", nil) },
			func() { HueRing("x", ui.NewSignal(360.0)) }, func() { HueRing("x", ui.NewSignal(-1.0)) }},
		`color: HueRing "" needs a hue from 0 to 360`: {func() { HueRing("", hue) }},
		"color: Eyedropper needs a label, colors and a color": {func() { Eyedropper("", list, v) },
			func() { Eyedropper("x", []s.Color{}, v) }, func() { Eyedropper("x", noColors, v) }, func() { Eyedropper("x", list, nil) }},
		"color: GradientEditor needs a label and two stops": {func() { GradientEditor("", two, GradientEditorOptions{}) },
			func() { GradientEditor("x", nil, GradientEditorOptions{}) },
			func() {
				GradientEditor("x", ui.NewSignalFunc([]ui.GradientStop{{}}, nil), GradientEditorOptions{})
			}},
		"color: GradientEditor stop 1 is at 2, outside 0 to 1": {func() {
			GradientEditor("x", ui.NewSignalFunc([]ui.GradientStop{{}, {At: 2}}, nil), GradientEditorOptions{})
		}},
		`color: SwatchGrid "x" needs colors, a color, Columns >= 1 and a name per color`: {
			func() { SwatchGrid("x", nil, v, SwatchGridOptions{}) },
			func() { SwatchGrid("x", list, nil, SwatchGridOptions{}) },
			func() { SwatchGrid("x", list, v, SwatchGridOptions{Columns: -1}) },
			func() { SwatchGrid("x", list, v, SwatchGridOptions{Names: []string{"a", "b"}}) }},
		"color: RecentColors needs a label, a color and Max >= 1": {
			func() { RecentColors("", list, v, RecentColorsOptions{}) },
			func() { RecentColors("x", list, nil, RecentColorsOptions{}) },
			func() { RecentColors("x", list, v, RecentColorsOptions{Max: -1}) }},
		`color: RecentColors "x" requires non-nil colors`: {func() { RecentColors("x", noColors, v, RecentColorsOptions{}) }},
		"color: Palette needs 2 to 20 steps, not 1":       {func() { Palette(red, PaletteOptions{Steps: 1}) }},
		"color: Palette needs 2 to 20 steps, not 21":      {func() { Palette(red, PaletteOptions{Steps: 21}) }},
		"color: Palette requires non-nil base":            {func() { Palette(noColor, PaletteOptions{}) }},
		"color: ColorName needs names":                    {func() { ColorName(red, nil) }},
		"color: ColorName entry 1 has no name":            {func() { ColorName(red, []NamedColor{{"Red", red}, {}}) }},
		"color: ColorName requires non-nil value":         {func() { ColorName(noColor, []NamedColor{{"Red", red}}) }},
		"color: Contrast requires non-nil fg or bg": {func() { Contrast(noColor, red, ContrastOptions{}) },
			func() { Contrast(red, noColor, ContrastOptions{}) }},
		"color: BeforeAfter requires non-nil before or after": {func() { BeforeAfter(noColor, red, BeforeAfterOptions{}) },
			func() { BeforeAfter(red, noColor, BeforeAfterOptions{}) }},
		"color: ThemePreview needs a label and a theme": {func() { ThemePreview("", ui.LightTheme()) },
			func() { ThemePreview("x", (*ui.Theme)(nil)) }},
		"color: ColorBlind needs colors": {func() { ColorBlind([]s.Color{}, ColorBlindOptions{}) },
			func() { ColorBlind(noColors, ColorBlindOptions{}) }},
	} {
		for _, view := range views {
			ran++
			uitest.Panics(t, want, func() { ui.Render(view, 400, 600, 1) })
		}
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestBadLaterValuesPanic(t *testing.T) {
	hue := ui.NewSignal(10.0)
	uitest.Open(t, func() { HueRing("Hue", hue) }, 600, 400)
	uitest.Panics(t, `color: HueRing "Hue" needs a hue from 0 to 360`, func() { hue.Set(360) })
	for want, bad := range map[string][]ui.GradientStop{
		"color: GradientEditor needs a label and two stops":     {{}},
		"color: GradientEditor stop 0 is at -1, outside 0 to 1": {{At: -1}, {At: 1}},
	} {
		good := []ui.GradientStop{{Color: red}, {Color: blue, At: 1}}
		stops := ui.NewSignalFunc(good, nil)
		uitest.Open(t, func() { GradientEditor("Fill", stops, GradientEditorOptions{}) }, 600, 400)
		uitest.Panics(t, want, func() { stops.Set(bad) })
		stops.Set(good)
	}
	colors := ui.NewSignalFunc([]s.Color{red, green}, nil)
	uitest.Open(t, func() { Eyedropper("Strip", colors, ui.NewSignal(red)) }, 600, 400)
	uitest.Panics(t, "color: Eyedropper needs a label, colors and a color", func() { colors.Set(nil) })
}
