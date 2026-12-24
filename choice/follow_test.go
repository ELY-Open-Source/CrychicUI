package choice

import (
	"image"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// setOutside checks that view follows the app to b.
func setOutside[T any](t *testing.T, name string, a, b T, view func(v *ui.Signal[T]) ui.Element) {
	t.Helper()
	changes, changed := count()
	open := func(v *ui.Signal[T]) *ui.Tester {
		tt := uitest.Open(t, uitest.Padded(func() { view(v).OnChange(changed) }), 420, 260)
		uitest.Rests(t, tt, name)
		return tt
	}
	v := ui.NewSignalFunc(a, nil)
	tt := open(v)
	before, old := uitest.Baseline(), tt.Image()
	v.Set(b)
	tt.Frame()
	uitest.Rests(t, tt, name)
	now, fresh := tt.Image(), open(ui.NewSignalFunc(b, nil)).Image()
	if differ(old, now) == 0 {
		t.Errorf("%s: a value the app sets does not show", name)
	}
	if n := differ(fresh, now); n != 0 {
		t.Errorf("%s: %d pixels differ from a view made with the value", name, n)
	}
	if *changes != 0 {
		t.Errorf("%s: an app change ran OnChange", name)
	}
	uitest.Cues(t, before)
}

// Every choice shows a value the app sets, in silence.
func TestChoicesFollowTheirValue(t *testing.T) {
	img, red, blue := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4))), s.RGB(200, 0, 0), s.RGB(0, 0, 200)
	list := []string{"A1", "B2", "C3"}
	tree := []TreeItem{{"a", "Ann", []TreeItem{{"b", "Bob", nil}}}, {"c", "Cid", nil}}
	icons := []SegmentItem{{"a", "Ann", "star"}, {"b", "Bob", "moon"}}
	type flag = *ui.Signal[bool]
	for name, view := range map[string]func(v flag) ui.Element{
		"Check":            func(v flag) ui.Element { return Check("L", v) },
		"CheckCard":        func(v flag) ui.Element { return CheckCard("L", "Body", v) },
		"Toggle":           func(v flag) ui.Element { return Toggle("L", v) },
		"ToggleRow":        func(v flag) ui.Element { return ToggleRow("L", "Body", v) },
		"LabeledSwitch":    func(v flag) ui.Element { return LabeledSwitch("L", v, LabeledSwitchOptions{}) },
		"IconToggle":       func(v flag) ui.Element { return IconToggle("L", "star", "moon", v) },
		"LockToggle":       func(v flag) ui.Element { return LockToggle("L", v) },
		"MuteToggle":       func(v flag) ui.Element { return MuteToggle("L", v) },
		"VisibilityToggle": func(v flag) ui.Element { return VisibilityToggle("L", v) },
	} {
		setOutside(t, name, false, true, view)
		setOutside(t, name+" off", true, false, view)
	}
	type text = *ui.Signal[string]
	for name, view := range map[string]func(v text) ui.Element{
		"Option":          func(v text) ui.Element { return Option("L", "B2", v) },
		"OptionCard":      func(v text) ui.Element { return OptionCard("L", "Body", "B2", v) },
		"OptionGroup":     func(v text) ui.Element { return OptionGroup("L", list, v, OptionGroupOptions{}) },
		"Segments":        func(v text) ui.Element { return Segments("L", list, v) },
		"ChipChoice":      func(v text) ui.Element { return ChipChoice("L", list, v) },
		"Listbox":         func(v text) ui.Element { return Listbox("L", list, v) },
		"SizeChoice":      func(v text) ui.Element { return SizeChoice("L", list, []string{"C3"}, v) },
		"SlotPicker":      func(v text) ui.Element { return SlotPicker("L", list, []string{"C3"}, v) },
		"Dropdown":        func(v text) ui.Element { return Dropdown("L", list, v) },
		"SearchDropdown":  func(v text) ui.Element { return SearchDropdown("L", list, v, SearchDropdownOptions{}) },
		"GroupedDropdown": func(v text) ui.Element { return GroupedDropdown("L", []DropdownGroup{{"g", "G", list}}, v) },
	} {
		setOutside(t, name, "A1", "B2", view)
	}
	for name, view := range map[string]func(v text) ui.Element{
		"IconSegments": func(v text) ui.Element { return IconSegments("L", icons, v) },
		"ColorChoice":  func(v text) ui.Element { return ColorChoice("L", []Swatch{{"a", "Red", red}, {"b", "Blue", blue}}, v) },
		"ImageChoice":  func(v text) ui.Element { return ImageChoice("L", []ImageItem{{"a", "Ann", img}, {"b", "Bob", img}}, v) },
		"PlanChoice": func(v text) ui.Element {
			return PlanChoice("L", []Plan{{ID: "a", Name: "Ann", Price: "1"}, {ID: "b", Name: "Bob", Price: "2"}}, v)
		},
		"TreeDropdown": func(v text) ui.Element { return TreeDropdown("L", tree, v, TreeDropdownOptions{}) },
	} {
		setOutside(t, name, "a", "b", view)
	}
	type several = *ui.Signal[[]string]
	for name, view := range map[string]func(v several) ui.Element{
		"CheckGroup":    func(v several) ui.Element { return CheckGroup(list, v, CheckGroupOptions{}) },
		"FilterChips":   func(v several) ui.Element { return FilterChips("L", list, v) },
		"ToggleSet":     func(v several) ui.Element { return ToggleSet("L", list, v) },
		"MultiDropdown": func(v several) ui.Element { return MultiDropdown("L", list, v) },
		"PickN":         func(v several) ui.Element { return PickN("L", list, 2, v, PickNOptions{}) },
		"Transfer":      func(v several) ui.Element { return Transfer(v, texts("Z9"), TransferOptions{}) },
	} {
		setOutside(t, name, []string{"A1"}, []string{"B2", "C3"}, view)
	}
	setOutside(t, "OptionTiles", []string{"a"}, []string{"b"}, func(v several) ui.Element {
		return OptionTiles("L", []Tile{{"a", "Ann", "star"}, {"b", "Bob", "moon"}}, v)
	})
	setOutside(t, "Cascade", []string{"c"}, []string{"a", "b"}, func(v several) ui.Element { return Cascade("L", tree, v) })
	type number = *ui.Signal[int]
	for name, view := range map[string]func(v number) ui.Element{
		"EmojiRating": func(v number) ui.Element { return EmojiRating("L", v, EmojiRatingOptions{}) },
		"Likert":      func(v number) ui.Element { return Likert("L", v, LikertOptions{}) },
		"NPS":         func(v number) ui.Element { return NPS("L", v, NPSOptions{}) },
		"StarRating":  func(v number) ui.Element { return StarRating("L", v, StarRatingOptions{}) },
		"Thumbs":      func(v number) ui.Element { return Thumbs("L", v, ThumbsOptions{}) },
		"YesNo":       func(v number) ui.Element { return YesNo("L", v, YesNoOptions{}) },
	} {
		setOutside(t, name, 0, 1, view)
	}
	setOutside(t, "TriCheck", TriOn, TriMixed, func(v *ui.Signal[TriState]) ui.Element { return TriCheck("L", v) })
	setOutside(t, "DayToggles", [7]bool{true}, [7]bool{3: true}, func(v *ui.Signal[[7]bool]) ui.Element {
		return DayToggles("L", v, DayTogglesOptions{})
	})
	setOutside(t, "ChoiceMatrix", map[string]string{"A1": "Ann"}, map[string]string{"A1": "Bob", "B2": "Ann"},
		func(v *ui.Signal[map[string]string]) ui.Element { return ChoiceMatrix(list, []string{"Ann", "Bob"}, v) })
}
