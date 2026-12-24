package input

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestOTPInput(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 200, func() ui.Element { return OTPInput(value, 4, OTPInputOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("12x34567")
	if value.Peek() != "1234" || *heard != 1 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Success)
}

func TestPinInput(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return PinInput(value, 4, PinInputOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("12")
	uitest.Settles(t, tt, "PinInput dots")
	if value.Peek() != "12" || textCount(tt, "•") != 2 {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
	tt.Type("34")
	uitest.Cues(t, before, sound.Tick, sound.Tick)
}

func TestTagInput(t *testing.T) {
	tags, draft := list(), text("")
	tt, heard := show(t, 400, 240, func() ui.Element { return TagInput(tags, draft, TagInputOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("design,")
	if !slices.Equal(tags.Peek(), []string{"design"}) || draft.Peek() != "" || !tt.HasExactText("design") || *heard != 1 {
		t.Fatalf("tags %q, draft %q, texts %q, heard %d", tags.Peek(), draft.Peek(), tt.Texts(), *heard)
	}
	uitest.Settles(t, tt, "TagInput chip")
	uitest.Cues(t, before, sound.Tick, sound.Pop)
	tt.Type("design")
	tt.Key(0, ui.KeyEnter)
	if len(tags.Peek()) != 2 || textCount(tt, "design") != 2 || draft.Peek() != "" {
		t.Errorf("a twin: tags %q, texts %q", tags.Peek(), tt.Texts())
	}
	was := *heard
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	if len(tags.Peek()) != 0 || *heard != was+2 {
		t.Errorf("tags %q, heard %d", tags.Peek(), *heard-was)
	}
	uitest.Cues(t, before, sound.Tick, sound.Pop, sound.Tick, sound.Pop, sound.Delete, sound.Delete)
	tags.Set([]string{"outside"})
	tt.Frame()
	if !tt.HasExactText("outside") || *heard != was+2 {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
}

func TestMentionInput(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 240, func() ui.Element { return MentionInput("Comment", value, []string{"Ada", "Grace"}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("Hello @a")
	uitest.Click(t, tt, "Ada")
	if value.Peek() != "Hello @Ada " || *heard != 2 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	tt.Frame()
	if tt.HasExactText("Ada") {
		t.Error("the list stays after a choice")
	}
	uitest.Cues(t, before, sound.Tick, sound.Select)
}

func TestCommandInput(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 240, func() ui.Element {
		return CommandInput("Command", value, []string{"delete", "duplicate"})
	})
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("/del")
	uitest.Click(t, tt, "delete")
	if value.Peek() != "/delete " || *heard != 2 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Select)
}

func TestInlineEdit(t *testing.T) {
	value := text("Draft")
	tt, heard := show(t, 400, 200, func() ui.Element { return InlineEdit(value, InlineEditOptions{}) })
	before := uitest.Baseline()
	edit := func(typed string, end ui.Key) {
		uitest.Click(t, tt, "Edit text")
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(typed)
		tt.Key(0, end)
	}
	edit("New title", ui.KeyEnter)
	if value.Peek() != "New title" || *heard != 1 || !tt.HasText("New title") {
		t.Errorf("value %q, heard %d, texts %q", value.Peek(), *heard, tt.Texts())
	}
	edit("Dropped", ui.KeyEscape)
	if value.Peek() != "New title" || *heard != 1 || !tt.HasText("New title") {
		t.Errorf("after Escape: value %q, heard %d, texts %q", value.Peek(), *heard, tt.Texts())
	}
	uitest.Cues(t, before, sound.Success)
	value.Set("Outside")
	tt.Frame()
	if !tt.HasText("Outside") || *heard != 1 {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
}

func TestEditableTitle(t *testing.T) {
	value := text("Draft")
	tt, heard := show(t, 400, 200, func() ui.Element { return EditableTitle(value, EditableTitleOptions{}) })
	uitest.Click(t, tt, "Edit text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("New")
	tt.Key(0, ui.KeyEnter)
	if value.Peek() != "New" || *heard != 1 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	value.Set("")
	tt.Frame()
	if !tt.HasText("Untitled") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSuggest(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 240, func() ui.Element { return Suggest("Fruit", value, []string{"Apple", "Pear"}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("ap")
	uitest.Click(t, tt, "Apple")
	if value.Peek() != "Apple" || *heard != 2 {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	tt.Frame()
	// The field itself is the one text left.
	if n := textCount(tt, "Apple"); n != 1 {
		t.Errorf("selected suggestion reopened: %q", tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick, sound.Select)
}

func TestComboField(t *testing.T) {
	selected := text("One")
	tt, heard := show(t, 400, 240, func() ui.Element { return ComboField("Choice", selected, []string{"One", "Two"}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Choice")
	uitest.Settles(t, tt, "ComboField popup")
	if *heard != 0 || selected.Peek() != "One" || !tt.HasExactText("Two") {
		t.Fatalf("opening chose %q, texts %q", selected.Peek(), tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Two")
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != "Two" || *heard != 1 {
		t.Errorf("selected %q, heard %d", selected.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Select)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	if !tt.HasExactText("Two") || selected.Peek() != "Two" {
		t.Errorf("left with other text: texts %q", tt.Texts())
	}
	selected.Set("One")
	tt.Frame()
	if !tt.HasExactText("One") || *heard != 1 {
		t.Errorf("outside change: texts %q, heard %d", tt.Texts(), *heard)
	}
}

func TestMultiCombo(t *testing.T) {
	chosen := list()
	tt, heard := show(t, 400, 240, func() ui.Element { return MultiCombo("Choose", chosen, []string{"One", "Two"}) })
	before := uitest.Baseline()
	for i := range 2 {
		uitest.Click(t, tt, "Choose")
		tt.Type("Two")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(chosen.Peek()) != i+1 || chosen.Peek()[i] != "Two" || *heard != i+1 {
			t.Fatalf("chosen %q, heard %d", chosen.Peek(), *heard)
		}
		if n := textCount(tt, "Two"); n != i+1 {
			t.Errorf("%d texts show for %d chips: %q", n, i+1, tt.Texts())
		}
	}
	uitest.Click(t, tt, "Remove Two")
	if len(chosen.Peek()) != 1 || *heard != 3 {
		t.Errorf("chosen %q, heard %d", chosen.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Pop, sound.Pop, sound.Delete)
	chosen.Set([]string{"One"})
	tt.Frame()
	if !tt.HasExactText("One") {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
}

func TestAddressField(t *testing.T) {
	value := ui.NewSignal(Address{})
	tt, heard := show(t, 500, 300, func() ui.Element { return AddressField(value, AddressFieldOptions{}) })
	before := uitest.Baseline()
	for _, line := range []string{"1 Main", "Springfield", "IL", "62701"} {
		tt.Key(0, ui.KeyTab)
		tt.Type(line)
	}
	if want := (Address{"1 Main", "Springfield", "IL", "62701"}); value.Peek() != want || *heard != 4 {
		t.Errorf("address %+v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, 4)...)
	value.Set(Address{City: "Tokyo"})
	tt.Frame()
	if !tt.HasExactText("Tokyo") || tt.HasText("Main") || *heard != 4 {
		t.Errorf("outside change: texts %q, heard %d", tt.Texts(), *heard)
	}
}

func TestNameField(t *testing.T) {
	given, family := text(""), text("")
	tt, heard := show(t, 500, 200, func() ui.Element { return NameField(given, family, NameFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("Ada")
	tt.Key(0, ui.KeyTab)
	tt.Type("Lovelace")
	if given.Peek() != "Ada" || family.Peek() != "Lovelace" || *heard != 2 {
		t.Errorf("%q %q, heard %d", given.Peek(), family.Peek(), *heard)
	}
}

func TestCardNumberField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return CardNumberField(value, CardNumberFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("4242424242424242")
	if value.Peek() != "4242 4242 4242 4242" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestExpiryField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return ExpiryField(value, ExpiryFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("1330")
	if value.Peek() != "13/30" || !tt.HasText("Use a month from 01 to 12.") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
}

func TestCVCField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return CVCField(value, CVCFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("12")
	if value.Peek() != "12" || !tt.HasText("Use three or four digits.") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
}

func TestIBANField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 500, 240, func() ui.Element { return IBANField(value, IBANFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("GB29NWBK60161331926819")
	if value.Peek() != "GB29 NWBK 6016 1331 9268 19" || tt.HasText("Check the IBAN checksum.") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("GB29NWBK60161331926818")
	if !tt.HasText("Check the IBAN checksum.") {
		t.Error("invalid checksum missing")
	}
}

func TestSlugField(t *testing.T) {
	title, slug, locked := text("My First Post"), text(""), ui.NewSignal(false)
	tt, heard := show(t, 400, 200, func() ui.Element { return SlugField(title, slug, locked, SlugFieldOptions{}) })
	if slug.Peek() != "my-first-post" || *heard != 0 {
		t.Fatalf("slug %q, heard %d", slug.Peek(), *heard)
	}
	title.Set("Second")
	tt.Frame()
	if slug.Peek() != "second" {
		t.Errorf("slug %q did not follow the title", slug.Peek())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Lock Slug")
	if !locked.Peek() || *heard != 1 {
		t.Errorf("locked %v, heard %d", locked.Peek(), *heard)
	}
	title.Set("New Title")
	tt.Frame()
	if slug.Peek() != "second" {
		t.Error("locked slug followed the title")
	}
	uitest.Click(t, tt, "Lock Slug")
	tt.Frame()
	if slug.Peek() != "second" {
		t.Error("unlocking alone changed the slug")
	}
	uitest.Cues(t, before, sound.Toggle, sound.Toggle)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if err := tt.Focus("Lock Slug"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Type("Mine")
	if !locked.Peek() || slug.Peek() != "mine" {
		t.Errorf("typing: locked %v, slug %q", locked.Peek(), slug.Peek())
	}
}

func TestSlugFieldTakesAPlainTitle(t *testing.T) {
	slug := text("")
	show(t, 400, 200, func() ui.Element { return SlugField("My Post", slug, ui.NewSignal(false), SlugFieldOptions{}) })
	if slug.Peek() != "my-post" {
		t.Errorf("slug %q", slug.Peek())
	}
}

func TestComboFieldPopupIsAsWideAsTheField(t *testing.T) {
	for _, spacing := range []float32{4, 6} {
		tt := uitest.Open(t, func() {
			th := *ui.LightTheme()
			th.Spacing = spacing
			ui.Current().SetTheme(&th)
			ComboField("Choice", text("One"), []string{"One", "Two"})
		}, 400, 240)
		closed := tt.Image()
		uitest.Click(t, tt, "Choice")
		uitest.Settles(t, tt, "ComboField popup")
		if !rectChanged(closed, tt.Image(), 380, 70, 400, 90) {
			t.Errorf("Spacing %v: the popup ends before the field does", spacing)
		}
	}
}
