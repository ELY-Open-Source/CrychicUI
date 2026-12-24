package input

import (
	"math"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestPercentFieldClampsTypedText(t *testing.T) {
	value := ui.NewSignal(42.0)
	tt, _ := show(t, 300, 200, func() ui.Element { return PercentField("Progress", value) })
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("150")
	if value.Peek() != 100 {
		t.Errorf("value %v", value.Peek())
	}
	before := uitest.Baseline()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("NaN")
	if value.Peek() != 100 {
		t.Errorf("value %v", value.Peek())
	}
	uitest.Cues(t, before)
}

func TestSuggestStaysDismissed(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 240, func() ui.Element { return Suggest("Fruit", value, []string{"Apple", "Pear"}) })
	tt.Key(0, ui.KeyTab)
	if tt.HasText("Apple") {
		t.Error("focus alone opened the suggestions")
	}
	tt.Type("ap")
	if !tt.HasText("Apple") || tt.HasText("Pear") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Apple") {
		t.Error("dismissed suggestion reopened")
	}
	tt.Type("p")
	if !tt.HasText("Apple") {
		t.Error("new text did not reopen the suggestions")
	}
}

func TestMentionStaysDismissed(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 240, func() ui.Element { return MentionInput("Comment", value, []string{"Ada", "Grace"}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("@a")
	if !tt.HasText("Ada") {
		t.Fatal("mention missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Ada") {
		t.Error("dismissed mention reopened")
	}
	typeEach(tt, " @a")
	if !tt.HasText("Ada") {
		t.Error("a second mention did not open")
	}
	tt.Type(" b")
	if tt.HasText("Ada") {
		t.Error("mentions stay after the word ended")
	}
}

func TestASCIIFormatters(t *testing.T) {
	if got := groupDigits("１２34", []int{3, 3, 4}); got != "34" {
		t.Errorf("phone digits %q", got)
	}
	if got := groupCardDigits("４２42"); got != "42" {
		t.Errorf("card digits %q", got)
	}
	if got := formatExpiry("１２30"); got != "30" {
		t.Errorf("expiry digits %q", got)
	}
	if got := formatIBAN("ＧＢ29"); got != "29" {
		t.Errorf("IBAN digits %q", got)
	}
}

func TestNumberFieldPrecision(t *testing.T) {
	ran := 0
	for _, tc := range []struct {
		step float64
		want string
	}{{0.0001, "0.0001"}, {0.25, "0.25"}, {0.125, "0.125"}} {
		t.Run(tc.want, func(t *testing.T) {
			ran++
			value := ui.NewSignal(0.0)
			tt, _ := show(t, 400, 200, func() ui.Element {
				return NumberField("Precision", value, NumberFieldOptions{Max: 10, Step: tc.step})
			})
			uitest.Click(t, tt, "Increase Precision")
			if value.Peek() != tc.step || !tt.HasText(tc.want) {
				t.Errorf("value %v, texts %q", value.Peek(), tt.Texts())
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestNumberFieldNoChangeAtLimit(t *testing.T) {
	value := ui.NewSignal(0.9999)
	tt, heard := show(t, 400, 200, func() ui.Element {
		return NumberField("Precision", value, NumberFieldOptions{Max: 1, Step: 0.0001})
	})
	uitest.Click(t, tt, "Increase Precision")
	if value.Peek() != 1 || *heard != 1 {
		t.Fatalf("value %v, heard %d", value.Peek(), *heard)
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Increase Precision")
	if *heard != 1 {
		t.Errorf("heard %d", *heard)
	}
	uitest.Cues(t, before)
}

func TestOTPInitialCompletePlaysNoCue(t *testing.T) {
	before := uitest.Baseline()
	show(t, 400, 200, func() ui.Element { return OTPInput(text("1234"), 4, OTPInputOptions{}) })
	uitest.Cues(t, before)
}

func TestOTPProgrammaticFillPlaysNoCue(t *testing.T) {
	value := text("12")
	tt, _ := show(t, 400, 200, func() ui.Element { return OTPInput(value, 4, OTPInputOptions{}) })
	before := uitest.Baseline()
	value.Set("1234")
	tt.Frame()
	uitest.Cues(t, before)
	// Completed once more by hand, it sounds.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("9")
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Success)
}

func TestInputValidation(t *testing.T) {
	nan, one, odd := ui.NewSignal(math.NaN()), ui.NewSignal(1.0), ui.NewSignal(-1)
	var noText *ui.Signal[string]
	bounds := "input: AutoTextArea needs valid line bounds"
	cases := []struct {
		want string
		make func()
	}{
		{"input: TextField needs a value", func() { TextField("Email", nil, TextFieldOptions{}) }},
		{"input: AutoTextArea needs a value", func() { AutoTextArea(nil, AutoTextAreaOptions{}) }},
		{bounds, func() { AutoTextArea(text(""), AutoTextAreaOptions{MinLines: 4, MaxLines: 2}) }},
		{"input: PasswordField needs a value", func() { PasswordField("Password", nil, PasswordFieldOptions{}) }},
		{"input: SearchInput needs a value", func() { SearchInput(nil, SearchInputOptions{}) }},
		{"input: EmailField needs a value", func() { EmailField("Email", nil, EmailFieldOptions{}) }},
		{"input: URLField needs a value", func() { URLField("Site", nil, URLFieldOptions{}) }},
		{"input: PhoneField needs a value", func() { PhoneField("Phone", nil, PhoneFieldOptions{}) }},
		{"input: NumberField needs a finite value", func() { NumberField("Count", nil, NumberFieldOptions{}) }},
		{"input: NumberField needs a finite value", func() { NumberField("Count", nan, NumberFieldOptions{}) }},
		{"input: NumberField needs a valid range and step", func() { NumberField("Count", one, NumberFieldOptions{Step: -1}) }},
		{"input: CurrencyField needs a finite value", func() { CurrencyField("Price", nil, CurrencyFieldOptions{}) }},
		{"input: CurrencyField needs a finite value", func() { CurrencyField("Price", nan, CurrencyFieldOptions{}) }},
		{"input: PercentField needs a finite value", func() { PercentField("Progress", nil) }},
		{"input: PercentField needs a finite value", func() { PercentField("Progress", nan) }},
		{"input: UnitField needs a finite value and selected unit", func() { UnitField("Size", one, text("px"), nil, UnitFieldOptions{}) }},
		{"input: UnitField needs units and a valid range", func() {
			UnitField("Size", one, text("px"), []string{"px"}, UnitFieldOptions{Min: 2, Max: 1})
		}},
		{"input: code input needs a value and 1-12 boxes", func() { OTPInput(text(""), 0, OTPInputOptions{}) }},
		{"input: code input needs a value and 1-12 boxes", func() { PinInput(nil, 4, PinInputOptions{}) }},
		{"input: TagInput needs tags and draft", func() { TagInput(nil, text(""), TagInputOptions{}) }},
		{"input: MentionInput needs a value and items", func() { MentionInput("Comment", text(""), nil) }},
		{"input: CommandInput needs a value and items", func() { CommandInput("Command", nil, []string{"a"}) }},
		{"input: inline edit needs a value", func() { InlineEdit(nil, InlineEditOptions{}) }},
		{"input: inline edit needs a value", func() { EditableTitle(nil, EditableTitleOptions{}) }},
		{"input: Suggest needs a value and suggestions", func() { Suggest("Fruit", text(""), nil) }},
		{"input: ComboField needs a selected option", func() { ComboField("Choice", text(""), nil) }},
		{"input: ComboField needs a selected option", func() { ComboField("Choice", nil, []string{"a"}) }},
		{"input: MultiCombo needs chosen items and options", func() { MultiCombo("Choose", list(), nil) }},
		{`input: MultiCombo "Choose" duplicate key One (keys must be unique)`, func() {
			MultiCombo("Choose", list(), []string{"One", "One", "Two"})
		}},
		{"input: AddressField needs a value", func() { AddressField(nil, AddressFieldOptions{}) }},
		{"input: NameField needs both values", func() { NameField(nil, text(""), NameFieldOptions{}) }},
		{"input: CardNumberField needs a value", func() { CardNumberField(nil, CardNumberFieldOptions{}) }},
		{"input: ExpiryField needs a value", func() { ExpiryField(nil, ExpiryFieldOptions{}) }},
		{"input: CVCField needs a value", func() { CVCField(nil, CVCFieldOptions{}) }},
		{"input: IBANField needs a value", func() { IBANField(nil, IBANFieldOptions{}) }},
		{"input: SlugField needs slug and lock state", func() { SlugField("Title", nil, ui.NewSignal(false), SlugFieldOptions{}) }},
		{"input: SlugField requires non-nil title", func() { SlugField(noText, text(""), ui.NewSignal(false), SlugFieldOptions{}) }},
		{"input: CountedField needs a value and positive limit", func() { CountedField("Bio", text(""), CountedFieldOptions{Max: -1}) }},
		{"input: AdornedField needs a value", func() { AdornedField("Amount", nil, nil, nil, AdornedFieldOptions{}) }},
		{"input: ClearableField needs a value", func() { ClearableField("Name", nil, ClearableFieldOptions{}) }},
		{"input: FloatingLabel needs a value", func() { FloatingLabel("Name", nil, FloatingLabelOptions{}) }},
		{"input: UnderlineField needs a value", func() { UnderlineField("Name", nil, UnderlineFieldOptions{}) }},
		{"input: FilledField needs a value", func() { FilledField("Name", nil, FilledFieldOptions{}) }},
		{"input: JSONField needs a value", func() { JSONField(nil, JSONFieldOptions{}) }},
		{"input: RegexField needs a pattern", func() { RegexField(nil, "a", RegexFieldOptions{}) }},
		{"input: RegexField requires non-nil sample", func() { RegexField(text(""), noText, RegexFieldOptions{}) }},
		{"input: KeyValueField needs rows", func() { KeyValueField(nil, KeyValueFieldOptions{}) }},
		{"input: ListField needs items", func() { ListField("Items", nil, ListFieldOptions{}) }},
		{"input: FilterSearch needs query, filters and selection", func() { FilterSearch(text(""), nil, list(), FilterSearchOptions{}) }},
		{"input: SearchHistory needs query and history", func() { SearchHistory(text(""), nil, SearchHistoryOptions{}) }},
		{"input: DebouncedSearch needs query and reported values", func() { DebouncedSearch("Find", nil, text(""), DebouncedSearchOptions{}) }},
		{"input: DebouncedSearch delay must be positive", func() {
			DebouncedSearch("Find", text(""), text(""), DebouncedSearchOptions{Delay: -1})
		}},
		{"input: VerifyField needs a code", func() { VerifyField("Code", nil, VerifyFieldOptions{}) }},
		{"input: VerifyField countdown must be positive", func() { VerifyField("Code", text(""), VerifyFieldOptions{Countdown: -1}) }},
		{"input: SignaturePad needs a positive size", func() { SignaturePad(SignaturePadOptions{Width: -1}) }},
		{"input: RichEditor needs a document", func() { RichEditor(nil) }},
		{"input: MarkdownEditor needs a source", func() { MarkdownEditor(nil, MarkdownEditorOptions{}) }},
		{"input: NoteInput needs a value", func() { NoteInput(nil, "Note") }},
		{"input: QuantityInput needs a value", func() { QuantityInput("Items", nil, QuantityInputOptions{}) }},
		{"input: QuantityInput needs a valid range", func() { QuantityInput("Items", odd, QuantityInputOptions{}) }},
		{"input: IPField needs a value", func() { IPField(nil, IPFieldOptions{}) }},
		{"input: PortField needs a value", func() { PortField("Port", odd, PortFieldOptions{}) }},
		{"input: MaskedField needs a value and digit slots", func() { MaskedField("Serial", text(""), "abc", MaskedFieldOptions{}) }},
		{"input: TemplateField needs a value and variables", func() { TemplateField("T", text(""), nil, TemplateFieldOptions{}) }},
		{"input: AutosizeInput needs a value", func() { AutosizeInput(nil, AutosizeInputOptions{}) }},
		{"input: AutosizeInput needs valid width bounds", func() { AutosizeInput(text(""), AutosizeInputOptions{MinWidth: 9, MaxWidth: 3}) }},
		{"input: InputGroup needs one value per label and an action", func() { InputGroup([]string{"a"}, nil, "Go", func() {}) }},
		{"input: InputGroup needs one value per label and an action", func() {
			InputGroup([]string{"a"}, []*ui.Signal[string]{text("")}, "Go", nil)
		}},
		{"input: InputGroup needs every value", func() { InputGroup([]string{"a"}, []*ui.Signal[string]{nil}, "Go", func() {}) }},
		{"input: FileNameField needs a name and extension", func() { FileNameField("File", text(""), " ", FileNameFieldOptions{}) }},
		{"input: ConfirmPassword needs both values", func() { ConfirmPassword(text(""), nil, ConfirmPasswordOptions{}) }},
	}
	for _, tc := range cases {
		uitest.Panics(t, tc.want, func() { ui.NewTester(tc.make, 100, 100) })
	}
}

func TestLaterBadValuePanics(t *testing.T) {
	weight, price, rate := ui.NewSignal(1.0), ui.NewSignal(1.0), ui.NewSignal(1.0)
	number, count, port, unit, choice := ui.NewSignal(1.0), ui.NewSignal(1), ui.NewSignal(1), text("g"), text("One")
	for _, tc := range []struct {
		want string
		make func()
		bad  func()
	}{
		{"input: NumberField needs a finite value", func() { NumberField("N", number, NumberFieldOptions{}) }, func() { number.Set(math.Inf(1)) }},
		{"input: QuantityInput needs a valid range", func() { QuantityInput("N", count, QuantityInputOptions{}) }, func() { count.Set(100) }},
		{"input: PortField needs a value", func() { PortField("P", port, PortFieldOptions{}) }, func() { port.Set(-1) }},
		{"input: UnitField needs a finite value and selected unit", func() {
			UnitField("U", ui.NewSignal(1.0), unit, []string{"g"}, UnitFieldOptions{})
		}, func() { unit.Set("kg") }},
		{"input: UnitField needs a finite value and selected unit", func() {
			UnitField("U", weight, text("g"), []string{"g"}, UnitFieldOptions{})
		}, func() { weight.Set(math.NaN()) }},
		{"input: CurrencyField needs a finite value", func() { CurrencyField("C", price, CurrencyFieldOptions{}) }, func() { price.Set(math.NaN()) }},
		{"input: PercentField needs a finite value", func() { PercentField("P", rate) }, func() { rate.Set(math.Inf(1)) }},
		{"input: ComboField needs a selected option", func() { ComboField("C", choice, []string{"One"}) }, func() { choice.Set("Two") }},
	} {
		tt := ui.NewTester(tc.make, 300, 200)
		uitest.Panics(t, tc.want, func() {
			tc.bad()
			tt.Frame()
		})
	}
}
