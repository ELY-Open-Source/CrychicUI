package input

import (
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestKeyValueFieldRemoveFirst(t *testing.T) {
	rows := ui.NewSignalFunc([]KeyValueRow{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}, nil)
	tt, _ := show(t, 500, 300, func() ui.Element { return KeyValueField(rows, KeyValueFieldOptions{}) })
	uitest.Click(t, tt, "Remove row")
	tt.Frame()
	if len(rows.Peek()) != 1 || rows.Peek()[0].Key != "b" || !tt.HasExactText("b") || tt.HasExactText("a") {
		t.Errorf("rows %+v, texts %q", rows.Peek(), tt.Texts())
	}
}

func TestListFieldRemoveFirst(t *testing.T) {
	items := list("a", "b")
	tt, _ := show(t, 500, 300, func() ui.Element { return ListField("Items", items, ListFieldOptions{}) })
	uitest.Click(t, tt, "Remove Item")
	tt.Frame()
	if len(items.Peek()) != 1 || items.Peek()[0] != "b" || !tt.HasExactText("b") || tt.HasExactText("a") {
		t.Errorf("items %q, texts %q", items.Peek(), tt.Texts())
	}
}

func TestMarkdownPreviewStaysVisible(t *testing.T) {
	tt, _ := show(t, 700, 300, func() ui.Element { return MarkdownEditor(text(""), MarkdownEditorOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("# Hello")
	uitest.Settles(t, tt, "MarkdownEditor preview")
	img, inked := tt.Image(), false
	for y := 12; y < 60; y++ {
		for x := 370; x < 500; x++ {
			inked = inked || !near(img, x, y, ui.LightTheme().Surface)
		}
	}
	if !inked {
		t.Error("preview text is transparent")
	}
}

func TestIPFieldPreservesDots(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return IPField(value, IPFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("192.168.1.1")
	if value.Peek() != "192.168.1.1" || tt.HasText("Each octet") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
}

func TestIPFieldIncrementalEntry(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return IPField(value, IPFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	for _, step := range []struct{ text, want string }{
		{"192", "192"}, {"168", "192.168"}, {"0", "192.168.0"}, {"1", "192.168.01"}, {"8", "192.168.018"}, {"1", "192.168.018.1"},
	} {
		tt.Type(step.text)
		if value.Peek() != step.want {
			t.Fatalf("after %q: %q, want %q", step.text, value.Peek(), step.want)
		}
	}
	tt.Key(ui.Cmd, ui.KeyA)
	for _, text := range []string{"192.", "168.", "0.", "1"} {
		tt.Type(text)
	}
	if value.Peek() != "192.168.0.1" {
		t.Errorf("dotted value %q", value.Peek())
	}
}

func TestIPFieldEditsFirstOctet(t *testing.T) {
	value := text("192.168.0.1")
	tt, _ := show(t, 400, 200, func() ui.Element { return IPField(value, IPFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDelete)
	tt.Type("1")
	if value.Peek() != "192.168.0.1" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestIPFieldRejectsNegativeOctets(t *testing.T) {
	tt, _ := show(t, 400, 200, func() ui.Element { return IPField(text("-1.2.3.4"), IPFieldOptions{}) })
	if !tt.HasText("Each octet must be 0 through 255.") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestIPFieldPlaceholderOverride(t *testing.T) {
	standard, _ := show(t, 400, 200, func() ui.Element { return IPField(text(""), IPFieldOptions{}) })
	custom, _ := show(t, 400, 200, func() ui.Element { return IPField(text(""), IPFieldOptions{Placeholder: "IPv4 address"}) })
	if !rectChanged(standard.Image(), custom.Image(), 0, 20, 300, 80) {
		t.Error("IP placeholder override did not render")
	}
}

func TestSignaturePadOffsetAndInk(t *testing.T) {
	heard, padAt := 0, ui.NewSignal[float32](50)
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(padAt)).Children(func() {
			SignaturePad(SignaturePadOptions{}).OnChange(func() { heard++ })
		})
	}, 500, 400)
	before, background := tt.Image(), ui.LightTheme().Background
	tt.Press(ui.Point{X: 60, Y: 60}, 0)
	tt.MoveTo(ui.Point{X: 100, Y: 60})
	drawn := tt.Image()
	tt.Release(ui.Point{X: 100, Y: 60})
	tt.Advance(100 * time.Millisecond)
	if !rectChanged(before, tt.Image(), 55, 55, 110, 70) {
		t.Fatal("stroke did not draw at the pad's offset")
	}
	tt.Advance(200 * time.Millisecond)
	if rectChanged(drawn, tt.Image(), 50, 50, 370, 240) {
		t.Error("the finished stroke lies elsewhere than the drawn one")
	}
	padAt.Set(100)
	tt.Frame()
	if !near(tt.Image(), 60, 60, background) {
		t.Error("old stroke remained after the pad moved")
	}
	if near(tt.Image(), 115, 110, background) || near(tt.Image(), 115, 110, ui.LightTheme().Surface) {
		t.Error("stroke did not move with the pad")
	}
	if heard != 1 || tt.Animating() {
		t.Errorf("heard %d, animating %v", heard, tt.Animating())
	}
}

func TestVerifyFieldCountsDown(t *testing.T) {
	tt, heard := show(t, 400, 240, func() ui.Element { return VerifyField("Code", text(""), VerifyFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Send code")
	for _, want := range []string{"Resend in 3s", "Resend in 2s", "Resend in 1s", "Send code"} {
		if !tt.HasText(want) {
			t.Errorf("%q not in %q", want, tt.Texts())
		}
		tt.Advance(time.Second)
	}
	uitest.Click(t, tt, "Send code")
	if *heard != 2 {
		t.Errorf("heard %d", *heard)
	}
	uitest.Cues(t, before, sound.Send, sound.Send)
}

func TestFloatingLabelClickFocuses(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return FloatingLabel("Email", value, FloatingLabelOptions{}) })
	tt.ClickAt(ui.Point{X: 20, Y: 32})
	tt.Type("a@b.co")
	if value.Peek() != "a@b.co" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestNoteInputClickFocuses(t *testing.T) {
	value := text("")
	tt, _ := show(t, 500, 300, func() ui.Element { return NoteInput(value, "Write a note") })
	tt.ClickAt(ui.Point{X: 20, Y: 24})
	tt.Type("A note")
	if value.Peek() != "A note" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestOTPInputClickFocuses(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return OTPInput(value, 4, OTPInputOptions{}) })
	tt.ClickAt(ui.Point{X: 20, Y: 20})
	tt.Type("12")
	if value.Peek() != "12" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestConfirmPasswordProgrammaticMatchPlaysNoCue(t *testing.T) {
	confirm := text("secret")
	before := uitest.Baseline()
	tt, _ := show(t, 400, 240, func() ui.Element { return ConfirmPassword(text("secret"), confirm, ConfirmPasswordOptions{}) })
	confirm.Set("other")
	tt.Frame()
	confirm.Set("secret")
	tt.Frame()
	uitest.Cues(t, before)
}

func TestCountedFieldZeroOptions(t *testing.T) {
	tt, _ := show(t, 400, 200, func() ui.Element { return CountedField("Bio", text(""), CountedFieldOptions{}) })
	if !tt.HasText("0/280") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestQuantityInputAtMaximum(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	value := ui.NewSignal(maxInt)
	tt, heard := show(t, 400, 200, func() ui.Element {
		return QuantityInput("Items", value, QuantityInputOptions{Max: maxInt})
	})
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase Items")
	if value.Peek() != maxInt || *heard != 0 {
		t.Errorf("value %d, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before)
}

func TestRegexAndJSONOverrides(t *testing.T) {
	regex, _ := show(t, 400, 200, func() ui.Element { return RegexField(text("a+"), "aa", RegexFieldOptions{Matches: "hits"}) })
	if !regex.HasText("1 hits") {
		t.Errorf("regex texts %q", regex.Texts())
	}
	standard, _ := show(t, 500, 300, func() ui.Element { return JSONField(text(""), JSONFieldOptions{}) })
	custom, _ := show(t, 500, 300, func() ui.Element { return JSONField(text(""), JSONFieldOptions{Placeholder: "Paste JSON"}) })
	if !rectChanged(standard.Image(), custom.Image(), 0, 20, 400, 120) {
		t.Error("placeholder override did not change the field")
	}
}

func TestPortFieldLabelOverride(t *testing.T) {
	tt, _ := show(t, 400, 200, func() ui.Element {
		return PortField("Port", ui.NewSignal(80), PortFieldOptions{Label: "Public port"})
	})
	if !tt.HasText("Public port") {
		t.Errorf("texts %q", tt.Texts())
	}
}
