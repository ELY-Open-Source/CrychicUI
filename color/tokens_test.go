package color

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A token equals the color it shows.
func TestTokensEqualTheirColor(t *testing.T) {
	accent := ui.LightTheme().Accent
	l, ch, h := oklch(red)
	turned := s.Oklch(float32(l), float32(ch), float32(h+180)).SRGB()
	list, ran := []s.Color{s.Palette.Accent, red}, 0
	for name, at := range map[string]struct {
		token, shows s.Color
		view         func(v *ui.Signal[s.Color]) ui.Element
	}{
		"SwatchGrid": {s.Palette.Accent, accent,
			func(v *ui.Signal[s.Color]) ui.Element { return SwatchGrid("Colors", list, v, SwatchGridOptions{}) }},
		"RecentColors": {s.Palette.Accent, accent,
			func(v *ui.Signal[s.Color]) ui.Element { return RecentColors("Colors", list, v, RecentColorsOptions{}) }},
		"Harmony": {s.LightDark(turned, black), turned,
			func(v *ui.Signal[s.Color]) ui.Element { return Harmony("Colors", red, v, HarmonyOptions{}) }},
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			for _, chosen := range []s.Color{at.token, at.shows} {
				e := edit(t, chosen, at.view)
				r := uitest.Find(t, e.Tester, hexOf(at.shows))
				if got := ink(e.Tester, r.X, r.Center().Y); !close(got, accent) {
					t.Errorf("value %v: ring %v, want %v", chosen, got, accent)
				}
				uitest.Click(t, e.Tester, hexOf(at.shows))
				e.holds(t, chosen, 0)
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestEyedropperKeepsAnEqualToken(t *testing.T) {
	token := s.Palette.Accent
	e := edit(t, token, func(v *ui.Signal[s.Color]) ui.Element { return Eyedropper("Strip", []s.Color{token, red}, v) })
	e.ClickAt(within(uitest.Find(t, e.Tester, "Strip"), 0.1, 0.5))
	e.holds(t, token, 0)
}
