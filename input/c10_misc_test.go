package input

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

func TestRichEditor(t *testing.T) {
	doc := richtext.NewDocument(richtext.NewText("Hello"))
	tt, heard := show(t, 500, 300, func() ui.Element { return RichEditor(doc) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Bold")
	if doc.Formatting().Bold != richtext.FormatOn || *heard != 1 || !tt.Checked("Bold") {
		t.Errorf("bold %v, heard %d", doc.Formatting().Bold, *heard)
	}
	uitest.Settles(t, tt, "RichEditor button")
	r := uitest.Find(t, tt, "Bold")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 24})
	tt.Type("x")
	if *heard != 2 {
		t.Errorf("typing: heard %d", *heard)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Tick)
}

func TestMarkdownEditor(t *testing.T) {
	source := text("")
	tt, heard := show(t, 700, 300, func() ui.Element { return MarkdownEditor(source, MarkdownEditorOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("# Hello")
	uitest.Settles(t, tt, "MarkdownEditor preview")
	if source.Peek() != "# Hello" || *heard != 1 || !tt.HasExactText("Hello") {
		t.Errorf("source %q, heard %d, texts %q", source.Peek(), *heard, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("# Goodbye")
	uitest.Settles(t, tt, "MarkdownEditor second preview")
	if !tt.HasExactText("Goodbye") || tt.HasExactText("Hello") {
		t.Errorf("texts %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestNoteInput(t *testing.T) {
	value := text("")
	tt, heard := show(t, 500, 300, func() ui.Element { return NoteInput(value, "Write a note") })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "NoteInput placeholder")
	tt.Type("A note")
	if value.Peek() != "A note" || *heard != 1 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestQuantityInput(t *testing.T) {
	value := ui.NewSignal(1)
	tt, heard := show(t, 400, 200, func() ui.Element { return QuantityInput("Items", value, QuantityInputOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase Items")
	uitest.Settles(t, tt, "QuantityInput value")
	if value.Peek() != 2 || *heard != 1 {
		t.Errorf("value %d, heard %d", value.Peek(), *heard)
	}
	uitest.Click(t, tt, "Decrease Items")
	uitest.Click(t, tt, "Decrease Items")
	uitest.Click(t, tt, "Decrease Items")
	if value.Peek() != 0 || *heard != 3 {
		t.Errorf("value %d, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick)
	value.Set(42)
	tt.Frame()
	if !tt.HasText("42") || *heard != 3 {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
}

func TestIPField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return IPField(value, IPFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("192168001001")
	if value.Peek() != "192.168.001.001" || tt.HasText("Each octet") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9999")
	if !tt.HasText("Each octet must be 0 through 255.") {
		t.Error("IP range error missing")
	}
}

func TestPortField(t *testing.T) {
	value := ui.NewSignal(80)
	tt, heard := show(t, 400, 200, func() ui.Element { return PortField("Port", value, PortFieldOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("70000")
	if value.Peek() != 80 || *heard != 0 || !tt.HasText("Use a port from 1 through 65535.") {
		t.Errorf("value %d, heard %d, texts %q", value.Peek(), *heard, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("8080")
	if value.Peek() != 8080 || *heard != 1 {
		t.Errorf("value %d, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestMaskedField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return MaskedField("Serial", value, "###-##", MaskedFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("123456")
	if value.Peek() != "123-45" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestTemplateField(t *testing.T) {
	value := text("Hello ")
	tt, heard := show(t, 500, 300, func() ui.Element {
		return TemplateField("Template", value, []string{"name", "date"}, TemplateFieldOptions{})
	})
	before := uitest.Baseline()
	uitest.Click(t, tt, "Insert variable")
	if err := tt.ChooseMenuItem("name"); err != nil {
		t.Fatal(err)
	}
	if value.Peek() != "Hello {name}" || *heard != 1 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Select)
}

func TestAutosizeInput(t *testing.T) {
	value := text("")
	var root ui.Element
	tt, _ := show(t, 500, 200, func() ui.Element {
		root = AutosizeInput(value, AutosizeInputOptions{Placeholder: "Name", MaxWidth: 200})
		return root
	})
	initial := root.LayoutBounds().W
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("A much longer name")
	uitest.Settles(t, tt, "AutosizeInput width")
	if w := root.LayoutBounds().W; w <= initial || w >= 200 {
		t.Errorf("width %v, initial %v", w, initial)
	}
	uitest.Cues(t, before, sound.Tick)
	tt.Type(" that goes on and on and on")
	uitest.Rests(t, tt, "AutosizeInput limit")
	if w := root.LayoutBounds().W; w != 200 {
		t.Errorf("width %v, want the limit 200", w)
	}
}

func TestInputGroup(t *testing.T) {
	host, port, clicked := text(""), text(""), 0
	tt, heard := show(t, 500, 200, func() ui.Element {
		return InputGroup([]string{"Host", "Port"}, []*ui.Signal[string]{host, port}, "Connect", func() { clicked++ })
	})
	tt.Key(0, ui.KeyTab)
	tt.Type("localhost")
	tt.Key(0, ui.KeyTab)
	tt.Type("8080")
	if host.Peek() != "localhost" || port.Peek() != "8080" || *heard != 2 {
		t.Errorf("%q %q, heard %d", host.Peek(), port.Peek(), *heard)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Connect")
	if clicked != 1 || *heard != 2 {
		t.Errorf("clicked %d, heard %d", clicked, *heard)
	}
	uitest.Cues(t, before, sound.Tap)
}

func TestFileNameField(t *testing.T) {
	name := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return FileNameField("File", name, ".pdf", FileNameFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("report")
	if name.Peek() != "report" || !tt.HasExactText(".pdf") {
		t.Errorf("name %q, texts %q", name.Peek(), tt.Texts())
	}
}

func TestConfirmPassword(t *testing.T) {
	password, confirm := text(""), text("")
	tt, heard := show(t, 400, 240, func() ui.Element { return ConfirmPassword(password, confirm, ConfirmPasswordOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("secret")
	tt.Key(0, ui.KeyTab)
	typeEach(tt, "secret")
	if !tt.HasText("Confirm password") || tt.HasText("Passwords do not match.") || *heard != 7 {
		t.Errorf("texts %q, heard %d", tt.Texts(), *heard)
	}
	uitest.Cues(t, before, append(slices.Repeat([]sound.Cue{sound.Tick}, 7), sound.Success)...)
	tt.Type("x")
	if !tt.HasText("Passwords do not match.") {
		t.Errorf("texts %q", tt.Texts())
	}
}
