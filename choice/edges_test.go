package choice

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

// pressSwap presses name, reorders, then releases there.
func pressSwap(t *testing.T, tt *ui.Tester, name string, reorder func()) {
	t.Helper()
	at := uitest.Find(t, tt, name).Center()
	tt.Press(at, 0)
	reorder()
	tt.Frame()
	tt.Release(at)
	tt.Frame()
}

func TestOptionsKeepIdentity(t *testing.T) {
	swapped := []string{"Beta", "Alpha", "Gamma"}
	labels, picked := texts("Alpha", "Beta", "Gamma"), ui.NewSignal("Gamma")
	tt := uitest.Open(t, func() { Segments("Greek", labels, picked) }, 400, 200)
	pressSwap(t, tt, "Alpha", func() { labels.Set(swapped) })
	if picked.Peek() != "Gamma" {
		t.Errorf("Segments: a reorder under the press picked %q", picked.Peek())
	}

	options, chosen := texts("Alpha", "Beta", "Gamma"), ui.NewSignal("Gamma")
	tt = uitest.Open(t, func() { Dropdown("Greek", options, chosen) }, 400, 400)
	uitest.Click(t, tt, "Greek")
	pressSwap(t, tt, "Alpha", func() { options.Set(swapped) })
	if chosen.Peek() != "Gamma" {
		t.Errorf("Dropdown: a reorder under the press chose %q", chosen.Peek())
	}

	latin := DropdownGroup{"la", "Latin", []string{"Gamma"}}
	groups := ui.NewSignalFunc([]DropdownGroup{{"gr", "Greek", []string{"Alpha", "Beta"}}, latin}, nil)
	letter := ui.NewSignal("Gamma")
	tt = uitest.Open(t, func() { GroupedDropdown("Letter", groups, letter) }, 400, 400)
	uitest.Click(t, tt, "Letter")
	pressSwap(t, tt, "Alpha", func() { groups.Set([]DropdownGroup{{"gr", "Greek", []string{"Beta", "Alpha"}}, latin}) })
	if letter.Peek() != "Gamma" {
		t.Errorf("GroupedDropdown: a reorder under the press chose %q", letter.Peek())
	}
}

func TestCascadeColumnsFollowPath(t *testing.T) {
	items := []TreeItem{
		{"n", "North", []TreeItem{{"w", "Warehouse", nil}, {"o", "Office", nil}}},
		{"s", "South", []TreeItem{{"w", "Warehouse", nil}, {"d", "Depot", nil}}},
	}
	path := texts("n")
	tt := uitest.Open(t, func() { Cascade("Site", items, path) }, 500, 300)
	pressSwap(t, tt, "Warehouse", func() { path.Set([]string{"s"}) })
	if !slices.Equal(path.Peek(), []string{"s"}) {
		t.Errorf("a press begun under North chose %q", path.Peek())
	}
}

func TestLongPopupsScroll(t *testing.T) {
	var many []string
	var leaves []TreeItem
	for i := 1; i <= 40; i++ {
		name := fmt.Sprintf("Option %02d", i)
		many = append(many, name)
		leaves = append(leaves, TreeItem{ID: name, Label: name})
	}
	ran := 0
	for _, p := range []struct {
		name string
		view func(chosen *ui.Signal[string])
	}{
		{"Dropdown", func(v *ui.Signal[string]) { Dropdown("Pick", many, v) }},
		{"GroupedDropdown", func(v *ui.Signal[string]) { GroupedDropdown("Pick", []DropdownGroup{{"all", "All", many}}, v) }},
		{"TreeDropdown", func(v *ui.Signal[string]) { TreeDropdown("Pick", leaves, v, TreeDropdownOptions{}) }},
		{"SearchDropdown", func(v *ui.Signal[string]) { SearchDropdown("Pick", many, v, SearchDropdownOptions{}) }},
		{"MultiDropdown", func(*ui.Signal[string]) { MultiDropdown("Pick", many, texts()) }},
	} {
		ran++
		tt := uitest.Open(t, uitest.Padded(func() { p.view(ui.NewSignal(many[0])) }), 320, 400)
		uitest.Click(t, tt, "Pick")
		tt.Frame()
		at := uitest.Find(t, tt, "Option 05").Center()
		for range 20 {
			tt.Scroll(at, 0, 200)
			tt.Frame()
		}
		if r := uitest.Find(t, tt, "Option 40"); r.H <= 0 || r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("%s: the last option stays out of reach at %v", p.name, r)
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// Popups open on the choice, however far down it is.
func TestPopupOpensOnTheChoice(t *testing.T) {
	var many []string
	for i := 1; i <= 40; i++ {
		many = append(many, fmt.Sprintf("Option %02d", i))
	}
	tt := uitest.Open(t, uitest.Padded(func() { Dropdown("Pick", many, ui.NewSignal("Option 30")) }), 320, 400)
	uitest.Click(t, tt, "Pick")
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleListItem, "Option 30")
	if !ok || !a.Focused || a.Bounds.H < 20 || a.Bounds.H < a.UnclippedBounds.H-1 {
		t.Errorf("found %v, focused %v, the choice shows %v of %v", ok, a.Focused, a.Bounds, a.UnclippedBounds)
	}
}

// A highlighted option that goes leaves the popup its keys.
func TestDropdownKeepsKeysAsOptionsGo(t *testing.T) {
	list, chosen := texts("A1", "B2", "C3"), ui.NewSignal("A1")
	tt := uitest.Open(t, func() { Dropdown("Pick", list, chosen) }, 300, 300)
	uitest.Click(t, tt, "Pick")
	tt.Key(0, ui.KeyDown)
	list.Set([]string{"A1", "C3"})
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if chosen.Peek() != "C3" {
		t.Errorf("End and Enter chose %q, want C3", chosen.Peek())
	}
}

func TestPanicsNameLabel(t *testing.T) {
	ran := 0
	for name, view := range map[string]func(){
		`"Sync"`:   func() { Check("Sync", nil) },
		`"Volume"`: func() { ValueSlider("Volume", ui.NewSignal(5.0), 0, 1, ValueSliderOptions{}) },
		`"Fruit"`:  func() { Dropdown("Fruit", []string{"Pear"}, ui.NewSignal("Kiwi")) },
		`"Greek"`:  func() { Segments("Greek", []string{"A", "A"}, ui.NewSignal("A")) },
	} {
		ran++
		func() {
			defer func() {
				if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), name) {
					t.Errorf("panic %v, want the label %s", r, name)
				}
			}()
			ui.Render(view, 300, 200, 1)
		}()
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// Popups keep their distance from the trigger.
func TestPopupKeepsItsGap(t *testing.T) {
	ran := 0
	for _, p := range []struct {
		name  string
		first string
		view  func()
	}{
		{"Dropdown", "Pear", func() { Dropdown("Pick", []string{"Pear", "Fig"}, ui.NewSignal("Fig")) }},
		{"MultiDropdown", "Pear", func() { MultiDropdown("Pick", []string{"Pear", "Fig"}, texts()) }},
		{"SearchDropdown", "Search", func() {
			SearchDropdown("Pick", []string{"Pear", "Fig"}, ui.NewSignal("Fig"), SearchDropdownOptions{})
		}},
	} {
		ran++
		tt := uitest.Open(t, uitest.Padded(p.view), 320, 300)
		uitest.Click(t, tt, "Pick")
		uitest.Rests(t, tt, p.name)
		at, first := uitest.Find(t, tt, "Pick"), uitest.Find(t, tt, p.first)
		// The panel adds 4 of padding and its border.
		if gap := first.Y - at.Y - at.H; gap < 8 {
			t.Errorf("%s: the first row starts %v under the trigger", p.name, gap)
		}
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}
