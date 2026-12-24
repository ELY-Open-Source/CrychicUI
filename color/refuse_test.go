package color

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// refusing shows view around a color that no edit changes.
func refusing(t *testing.T, start s.Color, view func(v *ui.Signal[s.Color]) ui.Element) *editor {
	t.Helper()
	e := edit(t, start, view)
	e.refuse = true
	return e
}

// now is what the slider called name tells.
func (e *editor) now(t *testing.T, name string) float64 {
	t.Helper()
	a, ok := e.AccessByRole(ui.RoleSlider, name)
	if !ok {
		t.Fatalf("no slider %q in %q", name, e.Texts())
	}
	return a.Now
}

func TestSwatchGridRefused(t *testing.T) {
	e := refusing(t, red, func(v *ui.Signal[s.Color]) ui.Element {
		return SwatchGrid("Swatches", []s.Color{red, green}, v, SwatchGridOptions{Names: []string{"Red", "Green"}})
	})
	for i := range 2 {
		uitest.Click(t, e.Tester, "Green")
		uitest.Rests(t, e.Tester, "a refused color")
		e.holds(t, red, i+1)
		if !e.Checked("Red") || e.Checked("Green") {
			t.Errorf("click %d: red checked %v, green %v", i+1, e.Checked("Red"), e.Checked("Green"))
		}
	}
}

func TestHexFieldRefused(t *testing.T) {
	e := refusing(t, red, func(v *ui.Signal[s.Color]) ui.Element { return HexField("Hex color", v, HexFieldOptions{}) })
	uitest.Click(t, e.Tester, "Hex color")
	e.retype("#00FF00")
	e.holds(t, red, 1)
	if got := e.field(t, "Hex color"); got != "#FF0000" {
		t.Errorf("a refused color stays as %q", got)
	}
}

func TestFieldsRefused(t *testing.T) {
	start, ran := s.RGB(0, 128, 255), 0
	for name, view := range map[string]func(v *ui.Signal[s.Color]) ui.Element{
		"R": func(v *ui.Signal[s.Color]) ui.Element { return RGBFields("Color", v, RGBFieldsOptions{}) },
		"H": func(v *ui.Signal[s.Color]) ui.Element { return HSLFields("Color", v, HSLFieldsOptions{}) },
		"L": func(v *ui.Signal[s.Color]) ui.Element { return OklchFields("Color", v, OklchFieldsOptions{}) },
	} {
		t.Run(name, func(t *testing.T) {
			ran++
			e := refusing(t, start, view)
			was := e.field(t, name)
			uitest.Click(t, e.Tester, name)
			for i := range 4 {
				if i < 3 {
					e.Key(0, ui.KeyUp)
				} else {
					e.retype("9")
				}
				e.holds(t, start, i+1)
				if got := e.field(t, name); got != was {
					t.Errorf("edit %d: %s holds %q, want %q", i+1, name, got, was)
				}
			}
		})
	}
	if ran == 0 {
		t.Error("no case ran")
	}
}

func TestFieldsRefusedAndRemoved(t *testing.T) {
	start := s.RGB(10, 20, 30)
	v, on := ui.NewSignal(start), ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Show(on, func() {
			RGBFields("Color", v, RGBFieldsOptions{}).OnChange(func() {
				v.Set(start)
				on.Set(false)
			})
		})
	}, 600, 300)
	uitest.Click(t, tt, "Increase")
	tt.Frame()
	if on.Peek() || len(tt.DisposedMemos()) > 0 {
		t.Errorf("shown %v, used after removal: %q", on.Peek(), tt.DisposedMemos())
	}
}

func TestAlphaSliderRefused(t *testing.T) {
	e := refusing(t, s.RGB(20, 40, 60), alphaSlider)
	e.Key(0, ui.KeyTab)
	keys(e.Tester, 3, ui.KeyLeft)
	e.holds(t, s.RGB(20, 40, 60), 3)
	if got := e.now(t, "Opacity"); got != 1 {
		t.Errorf("after refused keys the slider tells %v, want 1", got)
	}
}

func TestShadePadRefused(t *testing.T) {
	start := fromHSV(200, 0.5, 0.5, 255)
	e := refusing(t, start, shadePad)
	was := e.now(t, "Shade")
	e.Key(0, ui.KeyTab)
	keys(e.Tester, 3, ui.KeyRight)
	e.holds(t, start, 3)
	if got := e.now(t, "Shade"); got != was {
		t.Errorf("after refused keys the pad tells %v, want %v", got, was)
	}
}
