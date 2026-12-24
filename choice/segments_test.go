package choice

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSegments(t *testing.T) {
	view, icons := ui.NewSignal("Day"), ui.NewSignal("list")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			Segments("View", []string{"Day", "Week", "Month"}, view).OnChange(changed)
			IconSegments("Layout", []SegmentItem{{"list", "List", "list"}, {"grid", "Grid", "layout-grid"}}, icons).OnChange(changed)
		})
	}, 400, 160)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Month")
	if view.Peek() != "Month" || *changes != 1 {
		t.Fatalf("view %q changes %d", view.Peek(), *changes)
	}
	uitest.Settles(t, tt, "Segments thumb")
	uitest.Click(t, tt, "Grid")
	if icons.Peek() != "grid" || *changes != 2 {
		t.Fatalf("icons %q changes %d", icons.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	uitest.Settles(t, tt, "IconSegments thumb")
	const invalid = `choice: Segments "Greek" needs a label, items and a valid selection`
	rejects(t, invalid, func() { Segments("Greek", []string{}, view) })
	rejects(t, invalid, func() { Segments("Greek", []string{"A"}, nil) })
	rejects(t, invalid, func() { Segments("Greek", []string{"A"}, view) })
	rejects(t, `choice: IconSegments "Greek" items need an icon and a label`, func() {
		IconSegments("Greek", []SegmentItem{{"a", "A", ""}}, ui.NewSignal("a"))
	})
	rejects(t, `choice: IconSegments "Greek" duplicate key a (keys must be unique)`, func() {
		IconSegments("Greek", []SegmentItem{{"a", "A", "list"}, {"a", "B", "list"}}, ui.NewSignal("a"))
	})
	greek := ui.NewSignal("A")
	later(t, invalid, func() { Segments("Greek", []string{"A"}, greek) }, func() { greek.Set("Nope") })
}

func TestSegmentsLabelOverThumb(t *testing.T) {
	view := ui.NewSignal("Day")
	tt := uitest.Open(t, func() { Segments("View", []string{"Day", "Week", "Month"}, view) }, 400, 80)
	uitest.Click(t, tt, "Week")
	uitest.Settles(t, tt, "Segments thumb")
	r, img, dark := uitest.Find(t, tt, "Week"), tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); int(p.R)+int(p.G)+int(p.B) < 300 {
				dark++
			}
		}
	}
	if dark < 10 {
		t.Errorf("the chosen label is hidden: %d text pixels", dark)
	}
}

func TestChips(t *testing.T) {
	size, filters, toggles := ui.NewSignal("M"), texts(), texts()
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ChipChoice("Size", []string{"S", "M", "L"}, size).OnChange(changed)
			FilterChips("Filters", []string{"Open", "Mine"}, filters).OnChange(changed)
			ToggleSet("Style", []string{"Bold", "Italic"}, toggles).OnChange(changed)
		})
	}, 400, 200)
	before := uitest.Baseline()
	for _, name := range []string{"L", "Mine", "Italic", "Bold"} {
		uitest.Click(t, tt, name)
	}
	if size.Peek() != "L" || !slices.Equal(filters.Peek(), []string{"Mine"}) || !slices.Equal(toggles.Peek(), []string{"Italic", "Bold"}) || *changes != 4 {
		t.Fatalf("size %q filters %v toggled %v changes %d", size.Peek(), filters.Peek(), toggles.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select, sound.Toggle, sound.Toggle, sound.Toggle)
	uitest.Settles(t, tt, "chips")
	if !tt.HasText("1") {
		t.Errorf("filter count missing: %q", tt.Texts())
	}
	rejects(t, `choice: ChipChoice "x" needs a label and a valid selection`, func() { ChipChoice("x", []string{"A"}, size) })
	rejects(t, `choice: FilterChips "" needs a label`, func() { FilterChips("", []string{"A"}, texts()) })
	rejects(t, `choice: ToggleSet "" needs a label`, func() { ToggleSet("", []string{"A"}, texts()) })
	rejects(t, `choice: ToggleSet "x" needs a selection`, func() { ToggleSet("x", []string{"A"}, nil) })
}

func TestListbox(t *testing.T) {
	fruit := ui.NewSignal("Pear")
	changes, changed := count()
	tt := uitest.Open(t, func() { Listbox("Fruit", []string{"Apple", "Pear", "Plum"}, fruit).OnChange(changed) }, 240, 160)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Plum")
	if fruit.Peek() != "Plum" || *changes != 1 {
		t.Fatalf("fruit %q changes %d", fruit.Peek(), *changes)
	}
	uitest.Settles(t, tt, "Listbox highlight")
	tt.Key(0, ui.KeyUp)
	if fruit.Peek() != "Pear" {
		t.Errorf("arrow up gave %q", fruit.Peek())
	}
	uitest.Cues(t, before, sound.Select, sound.Select)
	rejects(t, `choice: Listbox "x" needs a label and a valid selection`, func() { Listbox("x", []string{"A"}, nil) })
}
