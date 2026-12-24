package input

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestTextField(t *testing.T) {
	value, problem := text(""), text("")
	tt, heard := show(t, 400, 240, func() ui.Element {
		return TextField("Email", value, TextFieldOptions{Placeholder: "name@example.com", Help: "We never share it.", Error: problem.Get})
	})
	uitest.Find(t, tt, "We never share it.")
	before := uitest.Baseline()
	r := uitest.Find(t, tt, "Email")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + 42})
	uitest.Settles(t, tt, "TextField focus")
	tt.Type("bad")
	if *heard != 1 {
		t.Errorf("heard %d", *heard)
	}
	uitest.Cues(t, before, sound.Tick)
	for _, msg := range []string{"Enter a valid address.", "Use another address."} {
		problem.Set(msg)
		tt.Frame()
		uitest.Find(t, tt, msg)
		uitest.Settles(t, tt, "TextField error")
	}
	if tt.HasText("We never share it.") {
		t.Error("help shows beside the error")
	}
	problem.Set("")
	tt.Frame()
	uitest.Find(t, tt, "We never share it.")
}

func TestAutoTextArea(t *testing.T) {
	value := text("")
	var area ui.Element
	tt, heard := show(t, 400, 300, func() ui.Element {
		area = AutoTextArea(value, AutoTextAreaOptions{Placeholder: "Notes"})
		return area
	})
	initial := area.LayoutBounds()
	before := uitest.Baseline()
	tt.ClickAt(ui.Point{X: initial.X + initial.W/2, Y: initial.Y + initial.H/2})
	tt.Type("one\ntwo\nthree\nfour\nfive")
	uitest.Settles(t, tt, "AutoTextArea height")
	if h := area.LayoutBounds().H; h <= initial.H {
		t.Errorf("height %v, initial %v", h, initial.H)
	}
	if *heard != 1 {
		t.Errorf("heard %d", *heard)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestPasswordField(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 240, func() ui.Element {
		return PasswordField("Password", value, PasswordFieldOptions{Placeholder: "Password"})
	})
	before := uitest.Baseline()
	r := uitest.Find(t, tt, "Password")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + 42})
	tt.Type("Abcdef1!")
	if value.Peek() != "Abcdef1!" || *heard != 1 || tt.HasText("Abcdef1!") {
		t.Errorf("value %q, heard %d, texts %q", value.Peek(), *heard, tt.Texts())
	}
	uitest.Click(t, tt, "Reveal Password")
	if *heard != 2 || !tt.HasText("Abcdef1!") {
		t.Errorf("heard %d, texts %q", *heard, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Toggle)
}

func TestSearchInput(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 200, func() ui.Element { return SearchInput(value, SearchInputOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("query")
	if value.Peek() != "query" || *heard != 1 {
		t.Fatalf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Settles(t, tt, "SearchInput clear")
	uitest.Click(t, tt, "Clear search")
	if value.Peek() != "" || *heard != 2 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	if err := tt.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	tt.Type("again")
	if value.Peek() != "again" {
		t.Fatal("input did not regain focus")
	}
	tt.Key(0, ui.KeyEscape)
	if value.Peek() != "" || *heard != 4 {
		t.Errorf("after Escape: value %q, heard %d", value.Peek(), *heard)
	}
	tt.Key(0, ui.KeyEscape)
	if *heard != 4 {
		t.Error("Escape in an empty field was heard")
	}
	uitest.Cues(t, before, sound.Tick, sound.Close, sound.Tick, sound.Close)
}

func TestEmailField(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 240, func() ui.Element { return EmailField("Email", value, EmailFieldOptions{Placeholder: "Email"}) })
	const problem = "Enter a valid email address."
	tt.Key(0, ui.KeyTab)
	tt.Type("bad")
	if tt.HasText(problem) {
		t.Error("error shows while typing")
	}
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	uitest.Settles(t, tt, "EmailField error")
	uitest.Find(t, tt, problem)
	if *heard != 1 {
		t.Errorf("heard %d", *heard)
	}
	tt.Key(0, ui.KeyTab)
	if tt.HasText(problem) {
		t.Error("error stays on focus")
	}
	tt.Type("a@b.co")
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	if tt.HasText(problem) {
		t.Error("a valid address errors")
	}
}

func TestURLField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 240, func() ui.Element { return URLField("Site", value, URLFieldOptions{Placeholder: "example.com"}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("%")
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	uitest.Settles(t, tt, "URLField error")
	uitest.Find(t, tt, "Enter a valid URL host.")
}

func TestPhoneField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return PhoneField("Phone", value, PhoneFieldOptions{Placeholder: "555"}) })
	r := uitest.Find(t, tt, "+1")
	tt.ClickAt(ui.Point{X: r.X + r.W + 40, Y: r.Y + r.H/2})
	tt.Type("15551234567")
	if value.Peek() != "155 512 3456 7" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestNumberField(t *testing.T) {
	value := ui.NewSignal(4.0)
	tt, heard := show(t, 300, 200, func() ui.Element { return NumberField("Copies", value, NumberFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase Copies")
	uitest.Settles(t, tt, "NumberField value")
	if value.Peek() != 5 || !tt.HasText("5") || *heard != 1 {
		t.Errorf("value %v, heard %d", value.Peek(), *heard)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if value.Peek() != 4 || *heard != 4 {
		t.Errorf("after keys: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 4)...)
	value.Set(42)
	tt.Frame()
	if !tt.HasText("42") || *heard != 4 {
		t.Errorf("outside change: texts %q, heard %d", tt.Texts(), *heard)
	}
}

func TestCurrencyField(t *testing.T) {
	value := ui.NewSignal(1.234)
	tt, heard := show(t, 400, 200, func() ui.Element { return CurrencyField("Price", value, CurrencyFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase")
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value.Peek() != 1.24 || *heard != 1 {
		t.Errorf("value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick)
	value.Set(7.777)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value.Peek() != 7.78 || *heard != 1 {
		t.Errorf("on blur: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestCurrencyFieldTyping(t *testing.T) {
	value := ui.NewSignal(1.0)
	tt, heard := show(t, 400, 200, func() ui.Element { return CurrencyField("Price", value, CurrencyFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	typeEach(tt, "1.239")
	cues := uitest.Baseline()
	if value.Peek() != 1.24 || *heard != 3 {
		t.Errorf("while typing: value %v, heard %d", value.Peek(), *heard)
	}
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value.Peek() != 1.24 || *heard != 3 {
		t.Errorf("on blur: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, cues)
}

func TestPercentField(t *testing.T) {
	value := ui.NewSignal(98.0)
	tt, heard := show(t, 300, 200, func() ui.Element { return PercentField("Progress", value) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	for range 3 {
		tt.Key(0, ui.KeyUp)
	}
	if value.Peek() != 100 || !tt.HasExactText("100") || *heard != 2 {
		t.Errorf("value %v, texts %q, heard %d", value.Peek(), tt.Texts(), *heard)
	}
	tt.Key(0, ui.KeyDown)
	if value.Peek() != 99 {
		t.Errorf("value %v", value.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
}

func TestNumberMirrors(t *testing.T) {
	percent, port := ui.NewSignal(42.0), ui.NewSignal(80)
	heard := 0
	tt := uitest.Open(t, func() {
		PercentField("Progress", percent).OnChange(func() { heard++ })
		PortField("Port", port, PortFieldOptions{}).OnChange(func() { heard++ })
	}, 300, 200)
	percent.Set(7)
	port.Set(443)
	tt.Frame()
	if !tt.HasExactText("7") || !tt.HasExactText("443") || heard != 0 {
		t.Errorf("texts %q, heard %d", tt.Texts(), heard)
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("250")
	if percent.Peek() != 100 || !tt.HasExactText("250") {
		t.Errorf("value %v, texts %q", percent.Peek(), tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.HasExactText("100") {
		t.Errorf("after blur: texts %q", tt.Texts())
	}
}

func TestUnitField(t *testing.T) {
	value, unit := ui.NewSignal(2.0), text("kg")
	tt, heard := show(t, 400, 200, func() ui.Element {
		return UnitField("Weight", value, unit, []string{"g", "kg"}, UnitFieldOptions{})
	})
	before := uitest.Baseline()
	uitest.Click(t, tt, "kg")
	if err := tt.ChooseMenuItem("g"); err != nil {
		t.Fatal(err)
	}
	if unit.Peek() != "g" || *heard != 1 || !tt.HasExactText("g") {
		t.Errorf("unit %q, heard %d", unit.Peek(), *heard)
	}
	uitest.Click(t, tt, "Increase")
	if value.Peek() != 3 || *heard != 2 {
		t.Errorf("value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Select, sound.Tick)
	unit.Set("kg")
	value.Set(9)
	tt.Frame()
	if !tt.HasExactText("kg") || !tt.HasExactText("9") || *heard != 2 {
		t.Errorf("outside change: texts %q, heard %d", tt.Texts(), *heard)
	}
}
