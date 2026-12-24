package form

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestAdvancedSearch(t *testing.T) {
	rules, searched := list[Rule](), 0
	before := uitest.Baseline()
	tt, changed := show(t, 700, 400, func() ui.Element {
		return AdvancedSearch([]string{"Title", "Author"}, rules, counts(&searched), AdvancedSearchOptions{})
	})
	click(t, tt, "Search")
	click(t, tt, "Add rule")
	typeInto(t, tt, "Value", "go")
	click(t, tt, "Add rule")
	uitest.Settles(t, tt, "AdvancedSearch add")
	if now := rules.Peek(); len(now) != 2 || now[0] != (Rule{"Title", "contains", "go"}) {
		t.Fatalf("rules %+v", now)
	}
	click(t, tt, "Remove rule")
	uitest.Settles(t, tt, "AdvancedSearch remove")
	if now := rules.Peek(); len(now) != 1 || now[0].Value != "" {
		t.Fatalf("after removing the first: %+v", now)
	}
	click(t, tt, "Search")
	if searched != 1 {
		t.Errorf("searched %d", searched)
	}
	heard(t, changed, 4, "two rules added, one typed in and one removed")
	cues(t, before, sound.Tap, sound.Tap, sound.Tap, sound.Tap)
	rules.Set([]Rule{{"Author", "is", "Ada"}})
	tt.Frame()
	holds(t, tt, "Field", "Author")
	holds(t, tt, "Value", "Ada")
	heard(t, changed, 0, "the app's own rules")
	rejects(t, "form: AdvancedSearch needs fields and rules", func() { AdvancedSearch(nil, rules, nop, AdvancedSearchOptions{}) })
}

func TestAdvancedSearchEmptyOperators(t *testing.T) {
	rules := list[Rule]()
	tt := open(t, 700, 300, func() { AdvancedSearch([]string{"Title"}, rules, nop, AdvancedSearchOptions{Operators: []string{}}) })
	click(t, tt, "Add rule")
	if now := rules.Peek(); len(now) != 1 || now[0].Op != "contains" {
		t.Errorf("rules %+v", now)
	}
}

func TestRemovedRowCollapses(t *testing.T) {
	rules := list(Rule{"Title", "is", "a"}, Rule{"Title", "is", "b"})
	tt := open(t, 700, 400, func() { AdvancedSearch([]string{"Title"}, rules, nop, AdvancedSearchOptions{}) })
	uitest.Rests(t, tt, "AdvancedSearch")
	from := uitest.Find(t, tt, "Add rule").Y
	click(t, tt, "Remove rule")
	tt.Advance(60_000_000)
	on := uitest.Find(t, tt, "Add rule").Y
	uitest.Rests(t, tt, "AdvancedSearch after a removal")
	if to := uitest.Find(t, tt, "Add rule").Y; !(from > on && on > to) {
		t.Errorf("Add rule went from %v over %v to %v, want a slide up", from, on, to)
	}
	holds(t, tt, "Value", "b")
}

func TestFilterPanel(t *testing.T) {
	picked := list[Filter]()
	facets := list(Facet{"color", "Color", []string{"Red", "Blue"}, []int{3, 5}}, Facet{"size", "Size", []string{"S"}, []int{2}})
	before := uitest.Baseline()
	tt, changed := show(t, 400, 400, func() ui.Element { return FilterPanel(facets, picked, FilterPanelOptions{}) })
	shown(t, tt, "5")
	hidden(t, tt, "Clear filters")
	click(t, tt, "Red")
	click(t, tt, "S")
	if now := picked.Peek(); len(now) != 2 || now[0] != (Filter{"color", "Red"}) {
		t.Fatalf("picked %+v", now)
	}
	click(t, tt, "Red")
	if now := picked.Peek(); len(now) != 1 || now[0] != (Filter{"size", "S"}) {
		t.Fatalf("after unpicking: %+v", now)
	}
	heard(t, changed, 3, "three clicks")
	click(t, tt, "Clear filters")
	uitest.Settles(t, tt, "FilterPanel")
	if len(picked.Peek()) != 0 || tt.HasText("Clear filters") {
		t.Errorf("picked %+v after clear", picked.Peek())
	}
	heard(t, changed, 1, "Clear")
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Tap)
	picked.Set([]Filter{{"color", "Blue"}})
	facets.Set([]Facet{{"color", "Color", []string{"Red", "Blue"}, []int{3, 9}}})
	tt.Frame()
	if n, ok := tt.AccessNamed("Blue"); !ok || !n.Checked {
		t.Errorf("Blue %+v (found %v), want it checked", n, ok)
	}
	shown(t, tt, "9")
	hidden(t, tt, "Size")
	heard(t, changed, 0, "the app's own filters")
	rejects(t, `form: FilterPanel facet "A" needs options with counts`, func() {
		FilterPanel([]Facet{{"a", "A", []string{"x"}, nil}}, picked, FilterPanelOptions{})
	})
	rejects(t, "form: FilterPanel needs facets and a selection", func() { FilterPanel([]Facet{}, picked, FilterPanelOptions{}) })
}

func TestSettingsForm(t *testing.T) {
	sounds, theme := ui.NewSignal(false), text("Light")
	tt, changed := show(t, 500, 300, func() ui.Element {
		return SettingsForm([]SettingGroup{{"General", []Setting{
			{Title: "Sounds", Description: "Play cues", On: sounds},
			{Title: "Theme", Choice: theme, Choices: []string{"Light", "Dark"}},
		}}})
	})
	shown(t, tt, "General")
	click(t, tt, "Sounds")
	if !sounds.Peek() {
		t.Error("the click left Sounds off")
	}
	heard(t, changed, 1, "a click")
	click(t, tt, "Theme")
	click(t, tt, "Dark")
	if theme.Peek() != "Dark" {
		t.Errorf("theme %q", theme.Peek())
	}
	heard(t, changed, 1, "a pick")
	theme.Set("Light")
	tt.Frame()
	holds(t, tt, "Theme", "Light")
	heard(t, changed, 0, "the app's own theme")
	rejects(t, `form: setting "X" needs a title and exactly one of On or Choice`, func() {
		SettingsForm([]SettingGroup{{"G", []Setting{{Title: "X", On: sounds, Choice: theme}}}})
	})
}

func TestProfileForm(t *testing.T) {
	v, saved := ui.NewSignalFunc(Profile{}, nil), 0
	before := uitest.Baseline()
	tt, changed := show(t, 500, 600, func() ui.Element { return ProfileForm(v, counts(&saved), ProfileFormOptions{}) })
	click(t, tt, "Save profile")
	click(t, tt, "Add link")
	typeInto(t, tt, "Link", "https://example.com")
	typeInto(t, tt, "Name", "Ada")
	click(t, tt, "Save profile")
	if p := v.Peek(); saved != 1 || p.Name != "Ada" || len(p.Links) != 1 || p.Links[0] != "https://example.com" {
		t.Fatalf("saved %d, value %+v", saved, p)
	}
	heard(t, changed, 3, "a link, its text and a name")
	click(t, tt, "Remove link")
	uitest.Settles(t, tt, "ProfileForm")
	if len(v.Peek().Links) != 0 {
		t.Errorf("links %q", v.Peek().Links)
	}
	heard(t, changed, 1, "a link removed")
	cues(t, before, sound.Tap, sound.Success, sound.Tap)
	v.Set(Profile{Name: "Bob", Bio: "Builder", Links: []string{"a.example"}})
	tt.Frame()
	holds(t, tt, "Bio", "Builder")
	holds(t, tt, "Link", "a.example")
	heard(t, changed, 0, "the app's own profile")
}

func TestAddressForm(t *testing.T) {
	addr, country := ui.NewSignal(input.Address{}), text("Canada")
	tt, changed := show(t, 500, 400, func() ui.Element {
		return AddressForm(addr, country, []string{"Canada", "Japan"}, AddressFormOptions{})
	})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Type("1 Main St")
	tt.Frame()
	if addr.Peek().Street != "1 Main St" {
		t.Errorf("street %q", addr.Peek().Street)
	}
	heard(t, changed, 1, "typing")
	country.Set("Japan")
	addr.Set(input.Address{City: "Kyoto"})
	tt.Frame()
	holds(t, tt, "Country", "Japan")
	holds(t, tt, "City", "Kyoto")
	heard(t, changed, 0, "the app's own address")
	rejects(t, `choice: Dropdown "Country" needs a label and a valid selection`, func() {
		AddressForm(addr, text("Mars"), []string{"Canada"}, AddressFormOptions{})
	})
}

func TestShippingForm(t *testing.T) {
	v := ui.NewSignal(Shipping{})
	speeds := []Speed{{"standard", "Standard", "Free, 5 days"}, {"express", "Express", "$9, 1 day"}}
	before := uitest.Baseline()
	tt, changed := show(t, 500, 600, func() ui.Element { return ShippingForm(v, speeds, ShippingFormOptions{}) })
	click(t, tt, "Express")
	if v.Peek().Speed != "express" {
		t.Errorf("speed %q", v.Peek().Speed)
	}
	heard(t, changed, 1, "a pick")
	cues(t, before, sound.Select)
	v.Set(Shipping{input.Address{City: "Oslo"}, "standard"})
	tt.Frame()
	holds(t, tt, "City", "Oslo")
	if n, ok := tt.AccessNamed("Standard"); !ok || !n.Checked {
		t.Errorf("Standard %+v (found %v), want it checked", n, ok)
	}
	heard(t, changed, 0, "the app's own value")
	rejects(t, "form: ShippingForm needs a value and speeds", func() { ShippingForm(v, nil, ShippingFormOptions{}) })
}
