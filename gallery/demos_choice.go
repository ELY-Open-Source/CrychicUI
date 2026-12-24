package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var choiceEntries = []Entry{
	{246, "Check", "choice", "Check box whose mark strokes in.", demoCheck},
	{247, "CheckCard", "choice", "Selectable card; border and check animate.", demoCheckCard},
	{248, "CheckGroup", "choice", "Checks under a parent that goes mixed.", demoCheckGroup},
	{249, "Toggle", "choice", "Switch whose knob springs across.", demoToggle},
	{250, "ToggleRow", "choice", "Setting row: title, description and switch.", demoToggleRow},
	{251, "Option", "choice", "Radio whose dot springs in.", demoOption},
	{252, "OptionCard", "choice", "Radio card with an animated border.", demoOptionCard},
	{253, "OptionGroup", "choice", "Radios in a row or column, one Tab stop.", demoOptionGroup},
	{254, "Segments", "choice", "Segmented control whose thumb slides.", demoSegments},
	{255, "IconSegments", "choice", "Icon-only segments with tooltips.", demoIconSegments},
	{256, "ToggleSet", "choice", "Joined toggles choosing several.", demoToggleSet},
	{257, "ChipChoice", "choice", "One choice among pill chips.", demoChipChoice},
	{258, "FilterChips", "choice", "Chips choosing several, with a rolling count.", demoFilterChips},
	{259, "Dropdown", "choice", "Select whose popup scales in; chosen row checked.", demoDropdown},
	{260, "MultiDropdown", "choice", "Select of checks with a count in its trigger.", demoMultiDropdown},
	{261, "GroupedDropdown", "choice", "Select with section titles.", demoGroupedDropdown},
	{262, "SearchDropdown", "choice", "Select whose popup filters as you type.", demoSearchDropdown},
	{263, "TreeDropdown", "choice", "Select of nested items that expand.", demoTreeDropdown},
	{264, "Cascade", "choice", "Columns that drill down; columns slide in.", demoCascade},
	{265, "Listbox", "choice", "Inline list choosing one; highlight slides.", demoListbox},
	{266, "Transfer", "choice", "Two lists; clicked items fly across.", demoTransfer},
	{267, "ValueSlider", "choice", "Slider with a value bubble on the knob.", demoValueSlider},
	{268, "RangeSlider", "choice", "Two knobs, values rolling above.", demoRangeSlider},
	{269, "TickSlider", "choice", "Stepped slider with ticks and labels.", demoTickSlider},
	{270, "VerticalSlider", "choice", "Slider rising from the bottom.", demoVerticalSlider},
}

func init() { register(choiceEntries...) }

func demoCheck(log func(string)) {
	a, b := ui.NewSignal(true), ui.NewSignal(false)
	ui.Column().Style(s.Gap(8)).Children(func() {
		choice.Check("Sync across devices", a).OnChange(func() { log(fmt.Sprintf("sync: %v", a.Peek())) })
		choice.Check("Show hidden files", b).OnChange(func() { log(fmt.Sprintf("hidden: %v", b.Peek())) })
	})
}

func demoCheckCard(log func(string)) {
	on := ui.NewSignal(false)
	ui.Column().Style(s.Gap(8), s.MaxWidth(360)).Children(func() {
		choice.CheckCard("Nightly backups", "Copies your files at 2 AM.", on).
			OnChange(func() { log(fmt.Sprintf("backups: %v", on.Peek())) })
	})
}

func demoCheckGroup(log func(string)) {
	sel := ui.NewSignalFunc([]string{"Mail"}, slices.Equal)
	choice.CheckGroup([]string{"Mail", "Calendar", "Messages"}, sel, choice.CheckGroupOptions{}).
		OnChange(func() { log(fmt.Sprintf("selected: %d", len(sel.Peek()))) })
}

func demoToggle(log func(string)) {
	on := ui.NewSignal(true)
	choice.Toggle("Wi-Fi", on).OnChange(func() { log(fmt.Sprintf("wi-fi: %v", on.Peek())) })
}

func demoToggleRow(log func(string)) {
	cues, dark := ui.NewSignal(true), ui.NewSignal(false)
	ui.Column().Style(s.MaxWidth(420)).Dividers(s.Rule{Width: 1, Color: s.Palette.Border}).Children(func() {
		choice.ToggleRow("Sound cues", "Play a cue on each action.", cues).
			OnChange(func() { log(fmt.Sprintf("sound: %v", cues.Peek())) })
		choice.ToggleRow("Dim at night", "Lower the brightness after sunset.", dark).
			OnChange(func() { log(fmt.Sprintf("dim: %v", dark.Peek())) })
	})
}

func demoOption(log func(string)) {
	size := ui.NewSignal("Small")
	ui.Column().Style(s.Gap(8)).Children(func() {
		for _, name := range []string{"Small", "Large"} {
			choice.Option(name, name, size).OnChange(func() { log("size: " + size.Peek()) })
		}
	})
}

func demoOptionCard(log func(string)) {
	plan := ui.NewSignal("Pro")
	ui.Column().Style(s.Gap(8), s.MaxWidth(360)).Children(func() {
		for _, p := range [][2]string{{"Pro", "For one person."}, {"Team", "For five or more."}} {
			choice.OptionCard(p[0], p[1], p[0], plan).OnChange(func() { log("plan: " + plan.Peek()) })
		}
	})
}

func demoOptionGroup(log func(string)) {
	align := ui.NewSignal("Left")
	choice.OptionGroup("Alignment", []string{"Left", "Center", "Right"}, align, choice.OptionGroupOptions{Row: true}).
		OnChange(func() { log("align: " + align.Peek()) })
}

func demoSegments(log func(string)) {
	ranges, view := []string{"Day", "Week", "Month"}, ui.NewSignal("Day")
	choice.Segments("Range", ranges, view).
		OnChange(func() { log(fmt.Sprintf("view: %d", slices.Index(ranges, view.Peek()))) })
}

func demoIconSegments(log func(string)) {
	view := ui.NewSignal("list")
	items := []choice.SegmentItem{{ID: "list", Label: "List", Icon: "list"}, {ID: "grid", Label: "Grid", Icon: "layout-grid"}, {ID: "columns", Label: "Columns", Icon: "columns-3"}}
	choice.IconSegments("Layout", items, view).OnChange(func() {
		i := slices.IndexFunc(items, func(it choice.SegmentItem) bool { return it.ID == view.Peek() })
		log("layout: " + items[i].Label)
	})
}

func demoToggleSet(log func(string)) {
	sel := ui.NewSignalFunc([]string{"Bold"}, slices.Equal)
	choice.ToggleSet("Style", []string{"Bold", "Italic", "Underline"}, sel).
		OnChange(func() { log("style: " + strings.Join(sel.Peek(), ", ")) })
}

func demoChipChoice(log func(string)) {
	size := ui.NewSignal("M")
	choice.ChipChoice("Size", []string{"XS", "S", "M", "L", "XL"}, size).OnChange(func() { log("size: " + size.Peek()) })
}

func demoFilterChips(log func(string)) {
	sel := ui.NewSignalFunc([]string(nil), slices.Equal)
	choice.FilterChips("Filters", []string{"Open", "Assigned to me", "Has PR", "Stale"}, sel).
		OnChange(func() { log(fmt.Sprintf("filters: %d", len(sel.Peek()))) })
}

func demoDropdown(log func(string)) {
	plan := ui.NewSignal("Free")
	choice.Dropdown("Plan", []string{"Free", "Pro", "Team", "Enterprise"}, plan).OnChange(func() { log("plan: " + plan.Peek()) })
}

func demoMultiDropdown(log func(string)) {
	sel := ui.NewSignalFunc([]string{"Bug"}, slices.Equal)
	choice.MultiDropdown("Labels", []string{"Bug", "Docs", "Feature", "UI"}, sel).
		OnChange(func() { log(fmt.Sprintf("labels: %d", len(sel.Peek()))) })
}

func demoGroupedDropdown(log func(string)) {
	city := ui.NewSignal("Paris")
	groups := []choice.DropdownGroup{
		{ID: "europe", Title: "Europe", Options: []string{"Paris", "Rome", "Berlin"}},
		{ID: "asia", Title: "Asia", Options: []string{"Tokyo", "Seoul"}},
	}
	choice.GroupedDropdown("City", groups, city).OnChange(func() { log("city: " + city.Peek()) })
}

func demoSearchDropdown(log func(string)) {
	lang := ui.NewSignal("Go")
	options := []string{"Go", "Rust", "Ruby", "Python", "TypeScript", "Swift", "Kotlin"}
	choice.SearchDropdown("Language", options, lang, choice.SearchDropdownOptions{}).
		OnChange(func() { log("language: " + lang.Peek()) })
}

// treeItemLabel finds the label of id, or nothing.
func treeItemLabel(items []choice.TreeItem, id string) string {
	for _, it := range items {
		if it.ID == id {
			return it.Label
		}
		if label := treeItemLabel(it.Children, id); label != "" {
			return label
		}
	}
	return ""
}

func demoTreeDropdown(log func(string)) {
	item := ui.NewSignal("guides")
	tree := []choice.TreeItem{
		{ID: "docs", Label: "Docs", Children: []choice.TreeItem{
			{ID: "guides", Label: "Guides"},
			{ID: "api", Label: "API", Children: []choice.TreeItem{{ID: "rest", Label: "REST"}, {ID: "graphql", Label: "GraphQL"}}},
		}},
		{ID: "blog", Label: "Blog"},
	}
	choice.TreeDropdown("Section", tree, item, choice.TreeDropdownOptions{}).
		OnChange(func() { log("section: " + treeItemLabel(tree, item.Peek())) })
}

func demoCascade(log func(string)) {
	path := ui.NewSignalFunc([]string(nil), slices.Equal)
	tree := []choice.TreeItem{
		{ID: "fr", Label: "France", Children: []choice.TreeItem{{ID: "paris", Label: "Paris"}, {ID: "lyon", Label: "Lyon"}}},
		{ID: "jp", Label: "Japan", Children: []choice.TreeItem{{ID: "tokyo", Label: "Tokyo"}, {ID: "osaka", Label: "Osaka"}}},
	}
	choice.Cascade("Place", tree, path).OnChange(func() {
		var names []string
		for _, id := range path.Peek() {
			names = append(names, treeItemLabel(tree, id))
		}
		log("place: " + strings.Join(names, " / "))
	})
}

func demoListbox(log func(string)) {
	fruit := ui.NewSignal("Apple")
	ui.Box().Style(s.Width(320)).Children(func() {
		choice.Listbox("Fruit", []string{"Apple", "Pear", "Plum", "Cherry"}, fruit).OnChange(func() { log("fruit: " + fruit.Peek()) })
	})
}

func demoTransfer(log func(string)) {
	left := ui.NewSignalFunc([]string{"Alpha", "Beta", "Delta"}, slices.Equal)
	right := ui.NewSignalFunc([]string{"Gamma"}, slices.Equal)
	ui.Box().Style(s.MaxWidth(520)).Children(func() {
		choice.Transfer(left, right, choice.TransferOptions{}).
			OnChange(func() { log(fmt.Sprintf("chosen: %d", len(right.Peek()))) })
	})
}

func demoValueSlider(log func(string)) {
	v := ui.NewSignal(40.0)
	ui.Box().Style(s.Width(320), s.Padding(24, 0)).Children(func() {
		choice.ValueSlider("Volume", v, 0, 100, choice.ValueSliderOptions{}).
			OnChange(func() { log(fmt.Sprintf("volume: %.0f", v.Peek())) })
	})
}

func demoRangeSlider(log func(string)) {
	low, high := ui.NewSignal(200.0), ui.NewSignal(800.0)
	ui.Box().Style(s.Width(320)).Children(func() {
		choice.RangeSlider("Price", low, high, 0, 1000, 50, choice.RangeSliderOptions{Format: "$%.0f"}).
			OnChange(func() { log(fmt.Sprintf("price: %.0f–%.0f", low.Peek(), high.Peek())) })
	})
}

func demoTickSlider(log func(string)) {
	v := ui.NewSignal(2.0)
	ui.Box().Style(s.Width(320)).Children(func() {
		o := choice.TickSliderOptions{Labels: []string{"XS", "S", "M", "L", "XL"}}
		choice.TickSlider("Size", v, 0, 4, 1, o).OnChange(func() { log("size: " + o.Labels[int(v.Peek())]) })
	})
}

func demoVerticalSlider(log func(string)) {
	v := ui.NewSignal(30.0)
	choice.VerticalSlider("Level", v, 0, 100, choice.VerticalSliderOptions{}).
		OnChange(func() { log(fmt.Sprintf("level: %.0f", v.Peek())) })
}
