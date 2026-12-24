package display

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFeature(t *testing.T) {
	tt := uitest.Open(t, func() { Feature("sparkles", "Fast", "Motion and sound") }, 300, 200)
	uitest.Settles(t, tt, "Feature")
	shows(t, tt, "Fast", "Motion and sound")
}

func TestMetric(t *testing.T) {
	value := ui.NewSignal(12.0)
	tt := uitest.Open(t, func() { Metric(value, "ms") }, 300, 200)
	uitest.Rests(t, tt, "Metric")
	change(tt, value, 42)
	uitest.Settles(t, tt, "Metric")
	shows(t, tt, "42 ms")
	refuses(t, "display: Metric needs a unit", func() { Metric(1, "") })
}

func TestStars(t *testing.T) {
	const bad = "display: Stars rating must fit the scale"
	rating, gold := ui.NewSignal(2.5), ui.LightTheme().Warning
	tt := uitest.Open(t, func() { Stars(rating, StarsOptions{}) }, 300, 200)
	uitest.Settles(t, tt, "Stars")
	measures(t, tt, ui.RoleMeter, "", 5, 2.5)
	star := func(i int) int { return painted(tt, ui.Rect{X: float32(i) * 20, W: 16, H: 16}, gold) }
	one := star(0)
	if one == 0 || star(1) != one || star(3) != 0 || star(4) != 0 {
		t.Errorf("gold pixels %d %d %d %d %d", one, star(1), star(2), star(3), star(4))
	}
	if half := star(2); half < one/3 || half > one*2/3 {
		t.Errorf("half a star has %d of %d gold pixels", half, one)
	}
	change(tt, rating, 4)
	measures(t, tt, ui.RoleMeter, "", 5, 4)
	if star(3) != one || star(4) != 0 {
		t.Errorf("a rating of 4 gives the fourth star %d of %d gold pixels", star(3), one)
	}
	later(t, bad, rating, 5.5, 1)
	refuses(t, bad, func() { Stars(6, StarsOptions{}) })
	refuses(t, bad, func() { Stars(0, StarsOptions{Max: -1}) })
}

func TestPrice(t *testing.T) {
	const bad = "display: Price needs nonnegative values and an old price"
	current, old := ui.NewSignal(10.0), ui.NewSignal(12.0)
	tt := uitest.Open(t, func() { Price(current, old, "USD") }, 300, 200)
	uitest.Rests(t, tt, "Price")
	shows(t, tt, "USD 10.00", "USD 12.00")
	change(tt, current, 11)
	uitest.Settles(t, tt, "Price")
	shows(t, tt, "USD 11.00", "USD 12.00")
	change(tt, current, 12)
	uitest.Rests(t, tt, "Price")
	if _, ok := tt.AccessNamed("USD 12.00"); !ok || len(tt.Texts()) != 1 {
		t.Errorf("texts %q, want no old price that equals the new", tt.Texts())
	}
	change(tt, old, 15)
	shows(t, tt, "USD 12.00", "USD 15.00")
	later(t, bad, old, 1, 20)
	refuses(t, bad, func() { Price(20, 10, "USD") })
	refuses(t, bad, func() { Price(-1, 10, "USD") })
	refuses(t, bad, func() { Price(1, 10, "") })
}

func TestVersion(t *testing.T) {
	const bad = "display: Version needs a version"
	version := ui.NewSignal("1.2.3")
	tt := uitest.Open(t, func() { Version(version) }, 300, 200)
	uitest.Rests(t, tt, "Version")
	shows(t, tt, "v1.2.3")
	change(tt, version, "v2.0.0")
	uitest.Settles(t, tt, "Version")
	shows(t, tt, "v2.0.0")
	later(t, bad, version, "", "3")
	refuses(t, bad, func() { Version("") })
}

func TestLegend(t *testing.T) {
	const bad = "display: Legend items need a label and color"
	th := ui.LightTheme()
	items := ui.NewSignalFunc([]LegendItem{{"a", "Now", s.Palette.Accent}, {"b", "Done", s.Palette.Success}}, nil)
	tt := uitest.Open(t, func() { Legend(items) }, 300, 200)
	uitest.Settles(t, tt, "Legend")
	shows(t, tt, "Now", "Done")
	if painted(tt, all, th.Accent) < 80 || painted(tt, all, th.Success) < 80 {
		t.Error("a swatch does not show")
	}
	change(tt, items, []LegendItem{{"a", "Today", s.Palette.Danger}})
	shows(t, tt, "Today")
	if painted(tt, all, th.Danger) < 80 || painted(tt, all, th.Success) != 0 {
		t.Error("the swatches do not follow")
	}
	later(t, bad, items, []LegendItem{{"a", "", s.Palette.Danger}}, nil)
	refuses(t, bad, func() { Legend([]LegendItem{{"a", "Now", s.Color{}}}) })
	refuses(t, bad, func() { Legend([]LegendItem{{"a", "Now", s.Color{R: 9, A: 255}}}) })
}

func TestSwatch(t *testing.T) {
	const bad = "display: Swatch needs a color"
	light, dark := ui.LightTheme(), ui.DarkTheme()
	color := ui.NewSignal(s.Palette.Accent)
	tt := uitest.Open(t, func() { Swatch(color) }, 300, 200)
	shows(t, tt, hexOf(light.Accent))
	tt.SetDark(true)
	tt.Frame()
	uitest.Rests(t, tt, "Swatch in the dark")
	shows(t, tt, hexOf(dark.Accent))
	tt.SetDark(false)
	tt.Frame()
	uitest.Rests(t, tt, "Swatch in the light")
	change(tt, color, s.Palette.Success)
	uitest.Settles(t, tt, "Swatch color")
	if !near(tt.Image(), 16, 16, light.Success) {
		t.Error("the sample did not turn Success")
	}
	change(tt, color, s.RGBA(1, 2, 3, 0.5))
	shows(t, tt, "#01020380")
	later(t, bad, color, s.Color{}, orange)
	refuses(t, bad, func() { Swatch(s.Color{}) })
	refuses(t, bad, func() { Swatch(s.Transparent) })
}

func hexOf(c s.Color) string {
	const digits = "0123456789ABCDEF"
	out := "#"
	for _, v := range []uint8{c.R, c.G, c.B} {
		out += string(digits[v>>4]) + string(digits[v&15])
	}
	return out
}

func TestStepList(t *testing.T) {
	const bad = "display: StepList needs steps and a valid current index"
	th, current := ui.LightTheme(), ui.NewSignal("one")
	steps := ui.NewSignalFunc([]StepListItem{{"one", "One"}, {"two", "Two"}, {"three", "Three"}}, nil)
	tt := uitest.Open(t, func() { StepList(steps, current) }, 300, 200)
	uitest.Rests(t, tt, "StepList")
	mark := func(i int, c s.Color) int { return painted(tt, ui.Rect{Y: float32(i) * 28, W: 20, H: 20}, c) }
	if mark(0, th.Accent) < 200 || mark(0, th.Success)+mark(1, th.Accent)+mark(1, th.Success) != 0 {
		t.Error("only the first mark should be Accent")
	}
	change(tt, current, "two")
	uitest.Settles(t, tt, "StepList current")
	if mark(0, th.Accent) != 0 || mark(0, th.Success) == 0 || mark(1, th.Accent) < 200 {
		t.Error("the first step is not done or the second not current")
	}
	shows(t, tt, "One", "Two", "Three")
	// The same step stays current as one before it goes.
	change(tt, steps, []StepListItem{{"two", "Second"}, {"three", "Three"}})
	shows(t, tt, "Second", "Three")
	uitest.Rests(t, tt, "StepList shorter")
	if mark(0, th.Accent) < 200 || mark(1, th.Accent) != 0 {
		t.Error("the current step did not keep its mark")
	}
	later(t, bad, current, "four", "three")
	change(tt, steps, nil)
	if len(tt.Texts()) != 0 {
		t.Errorf("texts %q in an emptied list", tt.Texts())
	}
	refuses(t, bad, func() { StepList([]StepListItem{{"one", "One"}}, "two") })
	refuses(t, bad, func() { StepList([]StepListItem{}, "one") })
}

func TestChecklist(t *testing.T) {
	green := ui.LightTheme().Success
	items := ui.NewSignalFunc([]ChecklistItem{{ID: "w", Label: "Write"}}, nil)
	tt := uitest.Open(t, func() { Checklist(items) }, 300, 200)
	uitest.Rests(t, tt, "Checklist")
	if painted(tt, all, green) != 0 {
		t.Error("an open item shows its check")
	}
	made := tt.Stats().Made
	change(tt, items, []ChecklistItem{{ID: "w", Label: "Write", Done: true}})
	if painted(tt, all, green) != 0 {
		t.Error("the check does not grow")
	}
	uitest.Settles(t, tt, "Checklist check")
	if painted(tt, all, green) == 0 || tt.Stats().Made != made {
		t.Errorf("no check, or %d nodes made for it", tt.Stats().Made-made)
	}
	shows(t, tt, "Write")
	change(tt, items, []ChecklistItem{{ID: "w", Label: "Rewrite"}})
	shows(t, tt, "Rewrite")
	uitest.Settles(t, tt, "Checklist uncheck")
	if painted(tt, all, green) != 0 {
		t.Error("the check stays")
	}
}

func TestPriceRejectsNaNOldPrice(t *testing.T) {
	refuses(t, "display: Price needs nonnegative values and an old price", func() { Price(10, math.NaN(), "USD") })
}
