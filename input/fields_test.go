package input

import (
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

type textCase struct {
	name string
	make func(v *ui.Signal[string]) ui.Element
	// typed becomes want; outside is what the app sets later.
	typed, want, outside string
}

func textCases() []textCase {
	type sig = *ui.Signal[string]
	return []textCase{
		{"TextField", func(v sig) ui.Element { return TextField("F", v, TextFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"AutoTextArea", func(v sig) ui.Element { return AutoTextArea(v, AutoTextAreaOptions{}) }, "Ada", "Ada", "Grace"},
		{"PasswordField", func(v sig) ui.Element { return PasswordField("F", v, PasswordFieldOptions{}) }, "Ada", "Ada", "Graceful1"},
		{"SearchInput", func(v sig) ui.Element { return SearchInput(v, SearchInputOptions{}) }, "Ada", "Ada", "Grace"},
		{"EmailField", func(v sig) ui.Element { return EmailField("F", v, EmailFieldOptions{}) }, "a@b", "a@b", "c@d.ef"},
		{"URLField", func(v sig) ui.Element { return URLField("F", v, URLFieldOptions{}) }, "a.b", "a.b", "other.c"},
		{"PhoneField", func(v sig) ui.Element { return PhoneField("F", v, PhoneFieldOptions{}) }, "15551234567", "155 512 3456 7", "999"},
		{"OTPInput", func(v sig) ui.Element { return OTPInput(v, 6, OTPInputOptions{}) }, "123", "123", "98765"},
		{"PinInput", func(v sig) ui.Element { return PinInput(v, 6, PinInputOptions{}) }, "123", "123", "98765"},
		{"MentionInput", func(v sig) ui.Element { return MentionInput("F", v, []string{"Ada"}) }, "Hi", "Hi", "Hello"},
		{"CommandInput", func(v sig) ui.Element { return CommandInput("F", v, []string{"go"}) }, "Hi", "Hi", "Hello"},
		{"Suggest", func(v sig) ui.Element { return Suggest("F", v, []string{"Ada"}) }, "Hi", "Hi", "Hello"},
		{"CardNumberField", func(v sig) ui.Element { return CardNumberField(v, CardNumberFieldOptions{}) }, "424242424", "4242 4242 4", "5555"},
		{"ExpiryField", func(v sig) ui.Element { return ExpiryField(v, ExpiryFieldOptions{}) }, "1230", "12/30", "01/31"},
		{"CVCField", func(v sig) ui.Element { return CVCField(v, CVCFieldOptions{}) }, "123", "123", "1"},
		{"IBANField", func(v sig) ui.Element { return IBANField(v, IBANFieldOptions{}) }, "gb29nwbk6", "GB29 NWBK 6", "DE12"},
		{"SlugField", func(v sig) ui.Element { return SlugField("", v, ui.NewSignal(false), SlugFieldOptions{}) }, "Post", "post", "other"},
		{"CountedField", func(v sig) ui.Element { return CountedField("F", v, CountedFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"AdornedField", func(v sig) ui.Element { return AdornedField("F", v, nil, nil, AdornedFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"ClearableField", func(v sig) ui.Element { return ClearableField("F", v, ClearableFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"FloatingLabel", func(v sig) ui.Element { return FloatingLabel("F", v, FloatingLabelOptions{}) }, "Ada", "Ada", "Grace"},
		{"UnderlineField", func(v sig) ui.Element { return UnderlineField("F", v, UnderlineFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"FilledField", func(v sig) ui.Element { return FilledField("F", v, FilledFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"JSONField", func(v sig) ui.Element { return JSONField(v, JSONFieldOptions{}) }, "[1]", "[1]", "{"},
		{"RegexField", func(v sig) ui.Element { return RegexField(v, "aa", RegexFieldOptions{}) }, "a", "a", "["},
		{"FilterSearch", func(v sig) ui.Element { return FilterSearch(v, []string{"UI"}, list(), FilterSearchOptions{}) }, "Ada", "Ada", "Grace"},
		{"SearchHistory", func(v sig) ui.Element { return SearchHistory(v, list(), SearchHistoryOptions{}) }, "Ada", "Ada", "Grace"},
		{"VerifyField", func(v sig) ui.Element { return VerifyField("F", v, VerifyFieldOptions{}) }, "12", "12", "987"},
		{"MarkdownEditor", func(v sig) ui.Element { return MarkdownEditor(v, MarkdownEditorOptions{}) }, "Ada", "Ada", "Grace"},
		{"NoteInput", func(v sig) ui.Element { return NoteInput(v, "Note") }, "Ada", "Ada", "Grace"},
		{"IPField", func(v sig) ui.Element { return IPField(v, IPFieldOptions{}) }, "1921680", "192.168.0", "10.0.0.1"},
		{"MaskedField", func(v sig) ui.Element { return MaskedField("F", v, "###-##", MaskedFieldOptions{}) }, "12345", "123-45", "9"},
		{"TemplateField", func(v sig) ui.Element { return TemplateField("F", v, []string{"name"}, TemplateFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"AutosizeInput", func(v sig) ui.Element { return AutosizeInput(v, AutosizeInputOptions{}) }, "Ada", "Ada", "Grace"},
		{"InputGroup", func(v sig) ui.Element { return InputGroup([]string{"F"}, []*ui.Signal[string]{v}, "Go", func() {}) }, "Ada", "Ada", "Grace"},
		{"FileNameField", func(v sig) ui.Element { return FileNameField("F", v, "txt", FileNameFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"NameField", func(v sig) ui.Element { return NameField(v, text(""), NameFieldOptions{}) }, "Ada", "Ada", "Grace"},
		{"ConfirmPassword", func(v sig) ui.Element { return ConfirmPassword(v, text(""), ConfirmPasswordOptions{}) }, "Ada", "Ada", "Graceful"},
	}
}

func TestTypingIsHeard(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := text("")
			tt, heard := show(t, 500, 300, func() ui.Element { return tc.make(v) })
			before := uitest.Baseline()
			tt.Key(0, ui.KeyTab)
			typeEach(tt, tc.typed)
			if v.Peek() != tc.want {
				t.Errorf("value %q, want %q", v.Peek(), tc.want)
			}
			if *heard != len(tc.typed) {
				t.Errorf("OnChange ran %d times for %d keys", *heard, len(tc.typed))
			}
			uitest.Cues(t, before, slices.Repeat([]sound.Cue{sound.Tick}, len(tc.typed))...)
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestOutsideChangeShows(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := text(tc.want)
			tt, heard := show(t, 500, 300, func() ui.Element { return tc.make(v) })
			uitest.Rests(t, tt, "first look")
			before, cues := tt.Image(), uitest.Baseline()
			v.Set(tc.outside)
			tt.Frame()
			uitest.Rests(t, tt, "outside change")
			if !rectChanged(before, tt.Image(), 0, 0, 500, 300) {
				t.Error("the new value does not show")
			}
			if v.Peek() != tc.outside || *heard != 0 {
				t.Errorf("value %q, OnChange ran %d times", v.Peek(), *heard)
			}
			uitest.Cues(t, cues)
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

// v0.8.3 left the caret behind each separator it wrote.
func TestCaretKeepsItsPlace(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		want, ok := map[string]string{
			"CardNumberField": "4782 4242 424", "ExpiryField": "17/82", "IBANField": "G78B 29NW BK6",
			"PhoneField": "178 555 1234 567", "MaskedField": "178-23", "CVCField": "1782",
		}[tc.name]
		if !ok {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := text(tc.want)
			tt, _ := show(t, 500, 300, func() ui.Element { return tc.make(v) })
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)
			typeEach(tt, "78")
			if v.Peek() != want {
				t.Errorf("value %q, want %q", v.Peek(), want)
			}
		})
	}
	if ran != 6 {
		t.Fatalf("%d cases ran, want 6", ran)
	}
}

func TestEveryFieldHasAName(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			tt, _ := show(t, 500, 300, func() ui.Element { return tc.make(text("")) })
			for _, a := range tt.AccessAll() {
				if a.Name == "" && (a.Role == ui.RoleTextField || a.Role == ui.RoleButton) && tc.name != "AutoTextArea" && tc.name != "AutosizeInput" {
					t.Errorf("no name on %+v", a)
				}
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestAnotherSpacing(t *testing.T) {
	var c *ui.Context
	var field, frame, stepper, code, note ui.Element
	tt := uitest.Open(t, func() {
		c = ui.Current()
		field = TextField("Name", text("Ada"), TextFieldOptions{})
		frame = SearchInput(text("Ada"), SearchInputOptions{})
		stepper = QuantityInput("Items", ui.NewSignal(1), QuantityInputOptions{})
		code = OTPInput(text("12"), 4, OTPInputOptions{})
		note = FloatingLabel("Email", text("a"), FloatingLabelOptions{})
	}, 500, 500)
	sizes := func() [5]float32 {
		return [5]float32{field.LayoutBounds().H, frame.LayoutBounds().H, stepper.LayoutBounds().H, code.LayoutBounds().W, note.LayoutBounds().H}
	}
	was := sizes()
	th := ui.LightTheme()
	th.Spacing = 8
	c.SetTheme(th)
	tt.Frame()
	uitest.Rests(t, tt, "another spacing")
	now := sizes()
	// gap and padding, padding, padding, boxes and gaps, height
	for i, grown := range [5]float32{20, 16, 16, 184, 56} {
		if d := now[i] - was[i] - grown; d > 0.5 || d < -0.5 {
			t.Errorf("size %d went from %v to %v, want %v more", i, was[i], now[i], grown)
		}
	}
}

func TestTimersEndWithTheirField(t *testing.T) {
	shown, code, query, reported := ui.NewSignal(true), text(""), text(""), text("")
	tt := uitest.Open(t, func() {
		ui.Show(shown, func() {
			VerifyField("Code", code, VerifyFieldOptions{})
			DebouncedSearch("Find", query, reported, DebouncedSearchOptions{})
		})
	}, 400, 300)
	uitest.Click(t, tt, "Send code")
	uitest.Click(t, tt, "Find") // the caption focuses its input
	tt.Type("query")
	running := tt.Timers()
	shown.Set(false)
	tt.Frame()
	// The caret's own timer is MyGo's.
	if n := running - tt.Timers(); n != 2 {
		t.Errorf("%d timers ended with their fields, want 2", n)
	}
	tt.Advance(5 * time.Second)
	if reported.Peek() != "" {
		t.Errorf("a removed search reported %q", reported.Peek())
	}
}
