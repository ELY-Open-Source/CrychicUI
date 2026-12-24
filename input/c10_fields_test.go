package input

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCountedField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return CountedField("Bio", value, CountedFieldOptions{Max: 10}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("123456789")
	uitest.Settles(t, tt, "CountedField warning")
	if value.Peek() != "123456789" || !tt.HasText("9/10") {
		t.Errorf("value %q, texts %q", value.Peek(), tt.Texts())
	}
	uitest.Cues(t, before, sound.Tick)
}

func TestAdornedField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element {
		return AdornedField("Amount", value, func() { ui.Text("$") }, func() { ui.Text("USD") }, AdornedFieldOptions{})
	})
	uitest.Find(t, tt, "$")
	uitest.Find(t, tt, "USD")
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "AdornedField focus")
	tt.Type("12")
	if value.Peek() != "12" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestClearableField(t *testing.T) {
	value := text("")
	tt, heard := show(t, 400, 200, func() ui.Element { return ClearableField("Name", value, ClearableFieldOptions{}) })
	before := uitest.Baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("Ada")
	uitest.Settles(t, tt, "ClearableField clear")
	uitest.Click(t, tt, "Clear Name")
	if value.Peek() != "" || *heard != 2 || tt.HasText("Clear Name") {
		t.Errorf("value %q, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, before, sound.Tick, sound.Close)
}

func TestFloatingLabel(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return FloatingLabel("Email", value, FloatingLabelOptions{}) })
	before := tt.Image()
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "FloatingLabel focus")
	if !rectChanged(before, tt.Image(), 10, 10, 90, 28) {
		t.Error("label did not float")
	}
	tt.Type("a@b.co")
	if value.Peek() != "a@b.co" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestUnderlineField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return UnderlineField("Name", value, UnderlineFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "UnderlineField focus")
	tt.Type("Ada")
	if value.Peek() != "Ada" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestFilledField(t *testing.T) {
	value := text("")
	tt, _ := show(t, 400, 200, func() ui.Element { return FilledField("Name", value, FilledFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	uitest.Settles(t, tt, "FilledField focus")
	tt.Type("Ada")
	if value.Peek() != "Ada" {
		t.Errorf("value %q", value.Peek())
	}
}

func TestJSONField(t *testing.T) {
	tt, _ := show(t, 500, 300, func() ui.Element { return JSONField(text(""), JSONFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Type("{")
	if !tt.HasText("Enter valid JSON.") {
		t.Fatal("JSON error missing")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(`{"ok":true}`)
	if tt.HasText("Enter valid JSON.") {
		t.Error("valid JSON still errors")
	}
}

func TestRegexField(t *testing.T) {
	pattern, sample := text("a+"), text("aa ba")
	tt, _ := show(t, 400, 200, func() ui.Element { return RegexField(pattern, sample, RegexFieldOptions{}) })
	uitest.Find(t, tt, "2 matches")
	sample.Set("a b a b a")
	tt.Frame()
	uitest.Find(t, tt, "3 matches")
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("[")
	if !tt.HasText("Enter a valid regular expression.") || tt.HasText("matches") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestKeyValueField(t *testing.T) {
	rows := ui.NewSignalFunc([]KeyValueRow{}, nil)
	tt, heard := show(t, 500, 300, func() ui.Element { return KeyValueField(rows, KeyValueFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add row")
	if len(rows.Peek()) != 1 || *heard != 1 {
		t.Fatalf("rows %d, heard %d", len(rows.Peek()), *heard)
	}
	was := rows.Peek()
	for _, name := range []string{"Key", "Value"} {
		if err := tt.Focus(name); err != nil {
			t.Fatal(err)
		}
		typeEach(tt, "ab")
	}
	if rows.Peek()[0] != (KeyValueRow{"ab", "ab"}) || *heard != 5 {
		t.Errorf("row %+v, heard %d", rows.Peek()[0], *heard)
	}
	if was[0] != (KeyValueRow{}) {
		t.Error("an edit wrote into the caller's old slice")
	}
	rows.Set([]KeyValueRow{{"outside", "1"}})
	tt.Frame()
	if !tt.HasExactText("outside") || *heard != 5 {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
	uitest.Click(t, tt, "Remove row")
	if len(rows.Peek()) != 0 || *heard != 6 {
		t.Errorf("rows %d, heard %d", len(rows.Peek()), *heard)
	}
	uitest.Cues(t, before, sound.Pop, sound.Tick, sound.Tick, sound.Tick, sound.Tick, sound.Delete)
}

func TestListField(t *testing.T) {
	items := list()
	tt, heard := show(t, 500, 300, func() ui.Element { return ListField("Items", items, ListFieldOptions{}) })
	before := uitest.Baseline()
	uitest.Click(t, tt, "Add item")
	if len(items.Peek()) != 1 || *heard != 1 {
		t.Fatalf("items %d, heard %d", len(items.Peek()), *heard)
	}
	if err := tt.Focus("Item"); err != nil {
		t.Fatal(err)
	}
	typeEach(tt, "First")
	if items.Peek()[0] != "First" || *heard != 6 {
		t.Errorf("item %q, heard %d", items.Peek()[0], *heard)
	}
	items.Set([]string{"twin", "twin"})
	tt.Frame()
	if textCount(tt, "twin") != 2 || *heard != 6 {
		t.Errorf("outside change: texts %q", tt.Texts())
	}
	uitest.Click(t, tt, "Remove Item")
	if len(items.Peek()) != 1 || *heard != 7 {
		t.Errorf("items %d, heard %d", len(items.Peek()), *heard)
	}
	uitest.Cues(t, before, sound.Pop, sound.Tick, sound.Tick, sound.Tick, sound.Tick, sound.Tick, sound.Delete)
}
