package gallery

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestColorDemosLog(t *testing.T) {
	click := func(labels ...string) func(*ui.Tester) error {
		return func(tt *ui.Tester) error {
			for _, l := range labels {
				if err := tt.Click(l); err != nil {
					return err
				}
				tt.Advance(300 * time.Millisecond)
			}
			return nil
		}
	}
	keys := func(ks ...ui.Key) func(*ui.Tester) error {
		return func(tt *ui.Tester) error {
			for _, k := range ks {
				tt.Key(0, k)
			}
			return nil
		}
	}
	bump := func(field string) func(*ui.Tester) error {
		return func(tt *ui.Tester) error {
			if err := click(field)(tt); err != nil {
				return err
			}
			tt.Key(0, ui.KeyUp)
			return nil
		}
	}
	pick := func(open string) func(*ui.Tester) error {
		return func(tt *ui.Tester) error {
			if err := click(open, "Hex")(tt); err != nil {
				return err
			}
			tt.Command("selectAll")
			tt.Type("00FF00")
			tt.Key(0, ui.KeyEnter)
			return nil
		}
	}
	acts := map[string]struct {
		do   func(*ui.Tester) error
		want string
	}{
		"Picker": {pick("Brand"), "#00FF00FF"},
		"Well":   {pick("Accent"), "#00FF00FF"},
		"HexField": {func(tt *ui.Tester) error {
			tt.Key(0, ui.KeyTab)
			tt.Command("selectAll")
			tt.Type("#00FF00")
			return nil
		}, "#00FF00FF"},
		"RGBFields":      {bump("R"), "#3C82F6FF"},
		"HSLFields":      {bump("H"), "#3B80F6FF"},
		"OklchFields":    {bump("L"), "#3D84F8FF"},
		"HueRing":        {keys(ui.KeyTab, ui.KeyRight), "hue 211"},
		"ShadePad":       {keys(ui.KeyTab, ui.KeyRight), "#3980F6FF"},
		"AlphaSlider":    {keys(ui.KeyTab, ui.KeyLeft), "alpha 252"},
		"SwatchGrid":     {click("#22C55E"), "#22C55EFF"},
		"Contrast":       {click("Darker text"), "#535353FF"},
		"GradientEditor": {click("Fill"), "3 stops"},
		"RecentColors":   {click("Choose another"), "4 recent"},
		"ColorName":      {click("Next color"), "#F97316FF"},
		"Harmony":        {keys(ui.KeyTab, ui.KeySpace), "#BB7700FF"},
		"ThemePreview":   {click("Switch theme"), "dark true"},
		"Eyedropper":     {click("Strip"), "#06B6D4FF"},
	}
	ran := 0
	for _, e := range Entries() {
		act, ok := acts[e.Name]
		if !ok || e.Category != "color" {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			ran++
			var logs []string
			tt := uitest.Open(t, func() { e.Demo(func(l string) { logs = append(logs, l) }) }, 900, 600)
			tt.Advance(time.Second)
			if err := act.do(tt); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !slices.Equal(logs, []string{act.want}) {
				t.Errorf("logs %q, want %q alone", logs, act.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestColorDemosFollow(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, click, shows string
		demo               func(log func(string))
	}{
		{"Contrast", "Darker text", "7.69:1", demoContrast},
		{"RecentColors", "Choose another", "#EF4444", demoRecentColors},
		{"ColorName", "Next color", "#F97316", demoColorName},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt := uitest.Open(t, func() { tc.demo(func(string) {}) }, 900, 600)
			if _, ok := tt.Find(tc.shows); ok {
				t.Fatalf("shows %q before the click", tc.shows)
			}
			uitest.Click(t, tt, tc.click)
			uitest.Find(t, tt, tc.shows)
			uitest.Rests(t, tt, tc.click)
		})
	}
	t.Run("ThemePreview", func(t *testing.T) {
		ran++
		tt := uitest.Open(t, func() { demoThemePreview(func(string) {}) }, 900, 600)
		uitest.Click(t, tt, "Switch theme")
		uitest.Rests(t, tt, "Switch theme")
		r, want := uitest.Find(t, tt, "Theme"), ui.DarkTheme().Background
		if p := tt.Image().RGBAAt(int(r.X+r.W)-8, int(r.Y+r.H)-8); p.R != want.R || p.G != want.G || p.B != want.B {
			t.Errorf("preview is %v, want the dark %v", p, want)
		}
	})
	if ran == 0 {
		t.Error("ran no case")
	}
}
