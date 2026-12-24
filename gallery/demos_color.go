package gallery

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/color"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var colorEntries = []Entry{
	{536, "Picker", "color", "A color field opening a picker.", demoPicker},
	{537, "Well", "color", "A swatch button opening a picker.", demoColorWell},
	{538, "HexField", "color", "Hex input with a swatch.", demoHexField},
	{539, "RGBFields", "color", "Red, green and blue fields.", demoRGBFields},
	{540, "HSLFields", "color", "Hue, saturation and lightness fields.", demoHSLFields},
	{541, "OklchFields", "color", "Oklch fields with a gamut note.", demoOklchFields},
	{542, "HueRing", "color", "A ring dragged for hue.", demoHueRing},
	{543, "ShadePad", "color", "Saturation and value on a pad.", demoShadePad},
	{544, "AlphaSlider", "color", "Opacity over a checkered track.", demoAlphaSlider},
	{545, "SwatchGrid", "color", "A grid of swatches; the chosen rings.", demoSwatchGrid},
	{546, "Palette", "color", "Shades of one hue, light to dark.", demoPalette},
	{547, "Contrast", "color", "Contrast ratio with AA and AAA marks.", demoContrast},
	{548, "GradientEditor", "color", "Stops dragged and added on a bar.", demoGradientEditor},
	{549, "RecentColors", "color", "Last colors chosen, newest first.", demoRecentColors},
	{550, "ColorName", "color", "The nearest named color.", demoColorName},
	{551, "Harmony", "color", "Complement, triad and analogous.", demoHarmony},
	{552, "BeforeAfter", "color", "Two swatches split by an arrow.", demoBeforeAfter},
	{553, "ThemePreview", "color", "A small window drawn in a theme.", demoThemePreview},
	{554, "Eyedropper", "color", "Pick a color from a strip.", demoEyedropper},
	{555, "ColorBlind", "color", "Colors as color-blind eyes see them.", demoColorBlind},
}

func init() { register(colorEntries...) }

// swatches is a demo palette.
var swatches = []s.Color{s.Hex("#EF4444"), s.Hex("#F97316"), s.Hex("#EAB308"), s.Hex("#22C55E"),
	s.Hex("#06B6D4"), s.Hex("#3B82F6"), s.Hex("#8B5CF6"), s.Hex("#EC4899")}

// tint is a demo color to edit.
func tint() *ui.Signal[s.Color] { return ui.NewSignal(s.Hex("#3B82F6")) }

// hex writes a demo log line for a color.
func hex(col s.Color) string { return fmt.Sprintf("#%02X%02X%02X%02X", col.R, col.G, col.B, col.A) }

func demoPicker(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.Picker("Brand", v).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoColorWell(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.Well("Accent", v).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoHexField(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.HexField("Hex color", v, color.HexFieldOptions{}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoRGBFields(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.RGBFields("Color", v, color.RGBFieldsOptions{}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoHSLFields(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.HSLFields("Color", v, color.HSLFieldsOptions{}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoOklchFields(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.OklchFields("Color", v, color.OklchFieldsOptions{}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoHueRing(log func(string)) {
	h := ui.NewSignal(210.0)
	ui.Column().Children(func() {
		color.HueRing("Hue", h).OnChange(func() { log(fmt.Sprintf("hue %.0f", h.Peek())) })
	})
}

func demoShadePad(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.ShadePad("Shade", v).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoAlphaSlider(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.AlphaSlider("Opacity", v).OnChange(func() { log(fmt.Sprintf("alpha %d", v.Peek().A)) })
	})
}

func demoSwatchGrid(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.SwatchGrid("Swatches", swatches, v, color.SwatchGridOptions{Columns: 4}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoPalette(log func(string)) {
	color.Palette(s.Hex("#3B82F6"), color.PaletteOptions{})
}

func demoContrast(log func(string)) {
	fg := ui.NewSignal(s.Hex("#767676"))
	ui.Column().Style(s.Gap(12)).Children(func() {
		color.Contrast(fg, s.Hex("#FFFFFF"), color.ContrastOptions{})
		button.Outline("Darker text", func() {
			fg.Set(fg.Peek().Mix(s.Hex("#000000"), 0.3))
			log(hex(fg.Peek()))
		})
	})
}

func demoGradientEditor(log func(string)) {
	stops := ui.NewSignalFunc([]ui.GradientStop{{Color: s.Hex("#3B82F6"), At: 0}, {Color: s.Hex("#EC4899"), At: 1}}, slices.Equal)
	ui.Column().Children(func() {
		color.GradientEditor("Fill", stops, color.GradientEditorOptions{}).
			OnChange(func() { log(fmt.Sprintf("%d stops", len(stops.Peek()))) })
	})
}

func demoRecentColors(log func(string)) {
	v, recent, next := tint(), ui.NewSignalFunc(swatches[5:], slices.Equal), 0
	ui.Column().Style(s.Gap(12)).Children(func() {
		color.RecentColors("Recent", recent, v, color.RecentColorsOptions{}).OnChange(func() { log(hex(v.Peek())) })
		button.Outline("Choose another", func() {
			recent.Set(append([]s.Color{swatches[next%5]}, recent.Peek()...))
			next++
			log(fmt.Sprintf("%d recent", len(recent.Peek())))
		})
	})
}

func demoColorName(log func(string)) {
	i := ui.NewSignal(0)
	names := []color.NamedColor{{Name: "Tomato", Color: s.Hex("#FF6347")}, {Name: "Gold", Color: s.Hex("#FFD700")},
		{Name: "Sea green", Color: s.Hex("#2E8B57")}, {Name: "Royal blue", Color: s.Hex("#4169E1")},
		{Name: "Orchid", Color: s.Hex("#DA70D6")}, {Name: "Slate gray", Color: s.Hex("#708090")}}
	ui.Column().Style(s.Gap(12)).Children(func() {
		color.ColorName(func() s.Color { return swatches[i.Get()%len(swatches)] }, names)
		button.Outline("Next color", func() {
			i.Set(i.Peek() + 1)
			log(hex(swatches[i.Peek()%len(swatches)]))
		})
	})
}

func demoHarmony(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.Harmony("Harmony", s.Hex("#3B82F6"), v, color.HarmonyOptions{}).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoBeforeAfter(log func(string)) {
	color.BeforeAfter(s.Hex("#94A3B8"), s.Hex("#3B82F6"), color.BeforeAfterOptions{})
}

func demoThemePreview(log func(string)) {
	dark, day, night := ui.NewSignal(false), ui.LightTheme(), ui.DarkTheme()
	ui.Row().Style(s.Gap(12)).Children(func() {
		color.ThemePreview("Theme", func() *ui.Theme {
			if dark.Get() {
				return night
			}
			return day
		})
		button.Outline("Switch theme", func() {
			dark.Set(!dark.Peek())
			log(fmt.Sprintf("dark %v", dark.Peek()))
		})
	})
}

func demoEyedropper(log func(string)) {
	v := tint()
	ui.Column().Children(func() {
		color.Eyedropper("Strip", swatches, v).OnChange(func() { log(hex(v.Peek())) })
	})
}

func demoColorBlind(log func(string)) {
	color.ColorBlind(swatches, color.ColorBlindOptions{})
}
