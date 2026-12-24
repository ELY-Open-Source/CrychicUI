package gallery

import (
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// openFx shows a demo alone and collects its log.
func openFx(t *testing.T, demo func(func(string))) (*ui.Tester, *[]string) {
	t.Helper()
	var logs []string
	tt := uitest.Open(t, uitest.Padded(func() { demo(func(l string) { logs = append(logs, l) }) }), 600, 300)
	tt.Advance(time.Second)
	return tt, &logs
}

// around copies the pixels near at, clear of borders.
func around(tt *ui.Tester, at ui.Point) []color.RGBA {
	var out []color.RGBA
	for y := int(at.Y) - 3; y <= int(at.Y)+3; y++ {
		for x := int(at.X) - 3; x <= int(at.X)+3; x++ {
			out = append(out, tt.Image().RGBAAt(x, y))
		}
	}
	return out
}

func TestFxHoverDemos(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, text string
		demo       func(func(string))
		want       []string
	}{
		{"Spotlight", "Every part moves", demoSpotlight, []string{"light on", "light off"}},
		{"MagicCard", "Magic card", demoMagicCard, []string{"glow on", "glow off"}},
		{"Trail", "Every part moves", demoTrail, []string{"trail on", "trail off"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, logs := openFx(t, tc.demo)
			r := uitest.Find(t, tt, tc.text)
			at := ui.Point{X: r.X + 24, Y: r.Y + r.H + 6}
			before := around(tt, at)
			for i := range 4 {
				tt.MoveTo(ui.Point{X: r.X + float32(i)*8, Y: at.Y})
				tt.Advance(50 * time.Millisecond)
			}
			if slices.Equal(around(tt, at), before) {
				t.Error("the pointer drew nothing: the component lost its handler")
			}
			// Right of the component, still inside the demo card.
			tt.MoveTo(ui.Point{X: 500, Y: r.Y})
			if !slices.Equal(*logs, tc.want) {
				t.Errorf("logs %q, want %q", *logs, tc.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

func TestFxClickDemos(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		name, target string
		demo         func(func(string))
		want         []string
	}{
		{"Confetti", "Celebrate", demoConfetti, []string{"run 1", "run 2"}},
		{"Fireworks", "Launch", demoFireworks, []string{"run 1", "run 2"}},
		{"Pattern", "Switch pattern", demoPattern, []string{"checks", "stripes"}},
		{"ClickBurst", "Every part moves", demoClickBurst, []string{"burst", "burst"}},
		{"WaterRipple", "Every part moves", demoWaterRipple, []string{"ripple", "ripple"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, logs := openFx(t, tc.demo)
			uitest.Click(t, tt, tc.target)
			uitest.Click(t, tt, tc.target)
			if !slices.Equal(*logs, tc.want) {
				t.Errorf("logs %q, want %q", *logs, tc.want)
			}
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
