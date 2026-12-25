package input

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// strokes lists border rows down the column x.
func strokes(tt *ui.Tester, x int, border s.Color) []int {
	img := tt.Image()
	var ys []int
	on := false
	for y := range img.Bounds().Dy() {
		hit := near(img, x, y, border)
		if hit && !on {
			ys = append(ys, y)
		}
		on = hit
	}
	return ys
}

func TestFieldsDrawOneFrame(t *testing.T) {
	ran, th := 0, ui.LightTheme()
	for name, field := range map[string]func(v *ui.Signal[string]){
		"SearchInput":     func(v *ui.Signal[string]) { SearchInput(v, SearchInputOptions{}) },
		"ClearableField":  func(v *ui.Signal[string]) { ClearableField("Name", v, ClearableFieldOptions{}) },
		"CardNumberField": func(v *ui.Signal[string]) { CardNumberField(v, CardNumberFieldOptions{}) },
		"AdornedField":    func(v *ui.Signal[string]) { AdornedField("Price", v, nil, nil, AdornedFieldOptions{}) },
		"PasswordField":   func(v *ui.Signal[string]) { PasswordField("Password", v, PasswordFieldOptions{}) },
		"FileNameField":   func(v *ui.Signal[string]) { FileNameField("File", v, "txt", FileNameFieldOptions{}) },
		"PercentField":    func(*ui.Signal[string]) { PercentField("Rate", ui.NewSignal(0.0)) },
		"PhoneField":      func(v *ui.Signal[string]) { PhoneField("Phone", v, PhoneFieldOptions{}) },
		"SlugField":       func(v *ui.Signal[string]) { SlugField("Title", v, ui.NewSignal(false), SlugFieldOptions{}) },
		"URLField":        func(v *ui.Signal[string]) { URLField("Site", v, URLFieldOptions{}) },
		"FloatingLabel":   func(v *ui.Signal[string]) { FloatingLabel("Email", v, FloatingLabelOptions{}) },
	} {
		ran++
		tt, _ := show(t, 420, 160, func() ui.Element {
			return ui.Column().Style(s.Width(400), s.Padding(10)).Children(func() { field(text("")) })
		})
		ys := strokes(tt, 240, th.Border)
		if len(ys) < 2 {
			t.Fatalf("%s: frame not found, strokes at %v", name, ys)
		}
		if mid := (ys[0] + ys[1]) / 2; !near(tt.Image(), 240, mid, th.Background) {
			t.Errorf("%s: input fill %v inside the frame, want %v", name, tt.Image().RGBAAt(240, mid), th.Background)
		}
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestFloatingLabelBorder(t *testing.T) {
	th := ui.LightTheme()
	tt, _ := show(t, 420, 160, func() ui.Element {
		return ui.Column().Style(s.Width(400), s.Padding(10)).Children(func() {
			FloatingLabel("Email", text(""), FloatingLabelOptions{})
		})
	})
	ys := strokes(tt, 240, th.Border)
	if len(ys) != 2 {
		t.Fatalf("frame strokes at %v, want two", ys)
	}
	mid := (ys[0] + ys[1]) / 2
	// One stroke: the background starts right inside it.
	if !near(tt.Image(), 11, mid, th.Background) {
		t.Errorf("inside the border %v, want %v", tt.Image().RGBAAt(11, mid), th.Background)
	}
	border := func(state string, want s.Color) {
		t.Helper()
		tt.Advance(time.Second)
		if !near(tt.Image(), 10, mid, want) {
			t.Errorf("%s border %v, want %v", state, tt.Image().RGBAAt(10, mid), want)
		}
	}
	inside, away := ui.Point{X: 200, Y: float32(mid)}, ui.Point{X: 200, Y: 150}
	border("resting", th.Border)
	tt.MoveTo(inside)
	border("hovered", th.Resolve(s.Palette.BorderStrong))
	tt.ClickAt(inside)
	border("focused and hovered", th.Accent)
	tt.MoveTo(away)
	border("focused", th.Accent)
}
