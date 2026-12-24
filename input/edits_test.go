package input

import (
	"slices"
	"strconv"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestUnitFieldLeavesTheValueAlone(t *testing.T) {
	value, cues := ui.NewSignal(72.5), uitest.Baseline()
	tt, heard := show(t, 400, 200, func() ui.Element {
		return UnitField("Weight", value, text("kg"), []string{"g", "kg"}, UnitFieldOptions{})
	})
	if value.Peek() != 72.5 || !tt.HasExactText("72") {
		t.Errorf("at mount: value %v, texts %q", value.Peek(), tt.Texts())
	}
	value.Set(80.4)
	tt.Frame()
	if value.Peek() != 80.4 || !tt.HasExactText("80") || *heard != 0 {
		t.Errorf("outside change: value %v, texts %q, heard %d", value.Peek(), tt.Texts(), *heard)
	}
	tt.Key(0, ui.KeyTab)
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value.Peek() != 80.4 || *heard != 0 {
		t.Errorf("on blur: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, cues)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("7.6")
	if value.Peek() != 8 || *heard != 1 {
		t.Errorf("typed: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Click(t, tt, "Increase")
	if value.Peek() != 9 || !tt.HasExactText("9") || *heard != 2 {
		t.Errorf("stepped: value %v, texts %q, heard %d", value.Peek(), tt.Texts(), *heard)
	}
	uitest.Cues(t, cues, sound.Tick, sound.Tick)
}

func TestCurrencyFieldRoundsOnBlurOnly(t *testing.T) {
	value, cues := ui.NewSignal(1.239), uitest.Baseline()
	tt, heard := show(t, 400, 200, func() ui.Element { return CurrencyField("Price", value, CurrencyFieldOptions{}) })
	if value.Peek() != 1.239 || !tt.HasExactText("1.24") {
		t.Errorf("at mount: value %v, texts %q", value.Peek(), tt.Texts())
	}
	value.Set(7.777)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if value.Peek() != 7.777 || !tt.HasExactText("7.78") {
		t.Errorf("before blur: value %v, texts %q", value.Peek(), tt.Texts())
	}
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value.Peek() != 7.78 || *heard != 0 {
		t.Errorf("on blur: value %v, heard %d", value.Peek(), *heard)
	}
	uitest.Cues(t, cues)
}

// The caller's OnChange takes each edit back.
func TestRefusedEditDoesNotStay(t *testing.T) {
	address, items := ui.NewSignal(Address{Street: "12"}), list("12")
	rows := ui.NewSignalFunc([]KeyValueRow{{Key: "12"}}, nil)
	weight, price := ui.NewSignal(12.0), ui.NewSignal(12.0)
	ran := 0
	for _, tc := range []struct {
		name, typed, want string
		make              func() ui.Element
		back              func()
	}{
		{"AddressField", "a", "12", func() ui.Element { return AddressField(address, AddressFieldOptions{}) },
			func() { address.Set(Address{Street: "12"}) }},
		{"ListField", "a", "12", func() ui.Element { return ListField("Items", items, ListFieldOptions{}) },
			func() { items.Set([]string{"12"}) }},
		{"KeyValueField", "a", "12", func() ui.Element { return KeyValueField(rows, KeyValueFieldOptions{}) },
			func() { rows.Set([]KeyValueRow{{Key: "12"}}) }},
		{"UnitField", "3", "12", func() ui.Element {
			return UnitField("Weight", weight, text("kg"), []string{"kg"}, UnitFieldOptions{})
		}, func() { weight.Set(12) }},
		{"CurrencyField", "3", "12.00", func() ui.Element { return CurrencyField("Price", price, CurrencyFieldOptions{}) },
			func() { price.Set(12) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			heard := 0
			tt := uitest.Open(t, func() {
				tc.make().OnChange(func() {
					heard++
					tc.back()
				})
			}, 500, 300)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyHome)
			tt.Type(tc.typed)
			if !tt.HasExactText(tc.want) || heard != 1 {
				t.Errorf("texts %q, heard %d", tt.Texts(), heard)
			}
			tt.Key(0, ui.KeyTab)
			if !tt.HasExactText(tc.want) || heard != 1 {
				t.Errorf("after blur: texts %q, heard %d", tt.Texts(), heard)
			}
		})
	}
	if ran == 0 {
		t.Fatal("no case ran")
	}
}

func TestCorrectedStepIsHeardOnce(t *testing.T) {
	for _, kept := range []float64{12, 10} {
		value, heard := ui.NewSignal(12.0), 0
		tt := uitest.Open(t, func() {
			UnitField("Weight", value, text("kg"), []string{"kg"}, UnitFieldOptions{}).OnChange(func() {
				heard++
				value.Set(kept)
			})
		}, 400, 200)
		uitest.Click(t, tt, "Increase")
		if want := strconv.Itoa(int(kept)); value.Peek() != kept || !tt.HasExactText(want) || heard != 1 {
			t.Errorf("kept %v: value %v, texts %q, heard %d", kept, value.Peek(), tt.Texts(), heard)
		}
	}
}

func TestRejectedTextIsNotHeard(t *testing.T) {
	ran := 0
	for _, tc := range textCases() {
		full, ok := map[string]string{
			"CardNumberField": "4242 4242 4", "ExpiryField": "12/30", "CVCField": "123", "IBANField": "GB29 NWBK 6",
			"PhoneField": "155 512", "IPField": "192.168.0.1", "MaskedField": "123-4", "OTPInput": "123", "PinInput": "123",
		}[tc.name]
		if !ok {
			continue
		}
		t.Run(tc.name, func(t *testing.T) {
			ran++
			v := text(full)
			tt, heard := show(t, 500, 300, func() ui.Element { return tc.make(v) })
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnd)
			for range 2 {
				tt.Type("-")
				if v.Peek() != full || *heard != 0 {
					t.Errorf("value %q, heard %d", v.Peek(), *heard)
				}
			}
			tt.Key(0, ui.KeyBackspace)
			if v.Peek() == full || *heard != 1 {
				t.Errorf("a real edit: value %q, heard %d", v.Peek(), *heard)
			}
		})
	}
	if ran != 9 {
		t.Fatalf("%d cases ran, want 9", ran)
	}
}

func TestSlugFieldHearsItsLock(t *testing.T) {
	slug, locked := text("post"), ui.NewSignal(false)
	tt, heard := show(t, 400, 200, func() ui.Element { return SlugField("Post", slug, locked, SlugFieldOptions{}) })
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Type("!")
	if slug.Peek() != "post" || !locked.Peek() || *heard != 1 {
		t.Errorf("slug %q, locked %v, heard %d", slug.Peek(), locked.Peek(), *heard)
	}
	tt.Type("!")
	if slug.Peek() != "post" || *heard != 1 {
		t.Errorf("once locked: slug %q, heard %d", slug.Peek(), *heard)
	}
}

// clickNamed clicks what has this role and name.
func clickNamed(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	all := tt.AccessAll()
	for _, a := range all {
		if a.Role == role && a.Name == name {
			tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
			return
		}
	}
	t.Fatalf("no role %v named %q in %+v", role, name, all)
}

func TestSameChoiceIsNotHeard(t *testing.T) {
	t.Run("InlineEdit", func(t *testing.T) {
		tt, heard := show(t, 400, 200, func() ui.Element { return InlineEdit(text("Draft"), InlineEditOptions{}) })
		uitest.Click(t, tt, "Edit text")
		tt.Key(0, ui.KeyEnter)
		if *heard != 0 || !tt.HasExactText("Draft") {
			t.Errorf("heard %d, texts %q", *heard, tt.Texts())
		}
	})
	t.Run("SearchHistory", func(t *testing.T) {
		query, history := text("a"), list("a", "b")
		tt, heard := show(t, 400, 300, func() ui.Element { return SearchHistory(query, history, SearchHistoryOptions{}) })
		uitest.Click(t, tt, "Use a")
		if *heard != 0 {
			t.Errorf("the query already set: heard %d", *heard)
		}
		if err := tt.Focus("Search"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnter)
		if *heard != 0 || !slices.Equal(history.Peek(), []string{"a", "b"}) {
			t.Errorf("saved twice: heard %d, history %q", *heard, history.Peek())
		}
	})
	t.Run("UnitField", func(t *testing.T) {
		tt, heard := show(t, 400, 200, func() ui.Element {
			return UnitField("Weight", ui.NewSignal(2.0), text("kg"), []string{"g", "kg"}, UnitFieldOptions{})
		})
		uitest.Click(t, tt, "kg")
		if err := tt.ChooseMenuItem("kg"); err != nil {
			t.Fatal(err)
		}
		if *heard != 0 {
			t.Errorf("heard %d", *heard)
		}
	})
	t.Run("ComboField", func(t *testing.T) {
		before := uitest.Baseline()
		tt, heard := show(t, 400, 240, func() ui.Element { return ComboField("Choice", text("One"), []string{"One", "Two"}) })
		uitest.Click(t, tt, "Choice")
		clickNamed(t, tt, ui.RoleListItem, "One")
		if *heard != 0 {
			t.Errorf("heard %d", *heard)
		}
		uitest.Cues(t, before, sound.Select)
	})
	t.Run("PortField", func(t *testing.T) {
		tt, heard := show(t, 400, 200, func() ui.Element { return PortField("Port", ui.NewSignal(80), PortFieldOptions{}) })
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyHome)
		tt.Type("0")
		if *heard != 0 || !tt.HasExactText("080") {
			t.Errorf("heard %d, texts %q", *heard, tt.Texts())
		}
	})
	t.Run("Suggest", func(t *testing.T) {
		value := text("")
		tt, heard := show(t, 400, 240, func() ui.Element { return Suggest("Fruit", value, []string{"Apple", "Apple pie"}) })
		tt.Key(0, ui.KeyTab)
		tt.Type("Apple")
		clickNamed(t, tt, ui.RoleButton, "Apple")
		if value.Peek() != "Apple" || *heard != 1 {
			t.Errorf("value %q, heard %d", value.Peek(), *heard)
		}
	})
	t.Run("SignaturePad", func(t *testing.T) {
		tt, heard := show(t, 400, 300, func() ui.Element { return SignaturePad(SignaturePadOptions{}) })
		uitest.Click(t, tt, "Clear signature")
		if *heard != 0 {
			t.Errorf("an empty pad cleared: heard %d", *heard)
		}
	})
}
