package data

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCSVPreview(t *testing.T) {
	text, header := ui.NewSignal("name,age\nAda,36\nGrace,45"), ui.NewSignal(true)
	changes, changed := count()
	tt := uitest.Open(t, func() { CSVPreview("Import", text, header, CSVPreviewOptions{}).OnChange(changed) }, 600, 400)
	uitest.Rests(t, tt, "preview")
	if !tt.HasText("Grace") || tt.HasText("Column 1") {
		t.Fatalf("with header %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "First row is a header")
	if header.Peek() || *changes != 1 || !tt.HasText("Column 1") {
		t.Fatalf("header %v, changed %d, %q", header.Peek(), *changes, tt.Texts())
	}
	uitest.Settles(t, tt, "fade")
	uitest.Cues(t, before, sound.Toggle)
	text.Set("a,b\nc")
	tt.Frame()
	if !tt.HasText("wrong number of fields") {
		t.Errorf("ragged rows show %q", tt.Texts())
	}
	text.Set("")
	tt.Frame()
	if !tt.HasText("No rows") || *changes != 1 {
		t.Errorf("empty shows %q, changed %d", tt.Texts(), *changes)
	}
}

func TestColumnMapper(t *testing.T) {
	mapping := texted("", "Email")
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ColumnMapper("Columns", []string{"full name", "mail"}, []string{"Name", "Email"}, mapping, ColumnMapperOptions{}).OnChange(changed)
	}, 600, 400)
	uitest.Click(t, tt, "Map full name")
	uitest.Settles(t, tt, "menu")
	before := uitest.Baseline()
	uitest.Click(t, tt, "Name")
	if !slices.Equal(mapping.Peek(), []string{"Name", "Email"}) || *changes != 1 {
		t.Fatalf("mapping %q, changed %d", mapping.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	uitest.Rests(t, tt, "menu gone")
	mapping.Set([]string{"", ""})
	tt.Frame()
	if tt.HasExactText("Email") || *changes != 1 {
		t.Errorf("app's mapping %q, changed %d", tt.Texts(), *changes)
	}
	rejects(t, `data: ColumnMapper "x" maps to "Phone", not a field`, func() {
		ColumnMapper("x", []string{"a"}, []string{"Name"}, texted("Phone"), ColumnMapperOptions{})
	})
	rejects(t, `data: ColumnMapper "x" needs sources, fields and a mapping per source`, func() {
		ColumnMapper("x", []string{"a"}, []string{"Name"}, texted(), ColumnMapperOptions{})
	})
}

func TestExportMenu(t *testing.T) {
	copied, open := "", ui.NewSignal(false)
	changes, changed := count()
	tt := uitest.Open(t, func() {
		ExportMenu("Export", []Export{{"csv", "CSV", "a,b"}, {"json", "JSON", `["a","b"]`}}, func(id string) { copied = id }, open).OnChange(changed)
	}, 500, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Export")
	uitest.Settles(t, tt, "menu")
	uitest.Click(t, tt, "JSON")
	if copied != "json" || open.Peek() || tt.Clipboard() != `["a","b"]` || *changes != 2 {
		t.Fatalf("copied %q, open %v, clipboard %q, changed %d", copied, open.Peek(), tt.Clipboard(), *changes)
	}
	uitest.Cues(t, before, sound.Open, sound.Pop)
}

func TestTableToolbarAndDensity(t *testing.T) {
	query, d := ui.NewSignal(""), ui.NewSignal(DensityDefault)
	changes, changed := count()
	hits, hit := count()
	tt := uitest.Open(t, func() {
		root, _, _ := TableToolbar("People", query, d, TableToolbarOptions{OnFilters: hit})
		root.OnChange(changed)
	}, 900, 200)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Filters")
	uitest.Click(t, tt, "Roomy")
	if *hits != 1 || d.Peek() != DensityRoomy || *changes != 1 {
		t.Fatalf("filters %d, density %v, changed %d", *hits, d.Peek(), *changes)
	}
	uitest.Click(t, tt, "Search")
	tt.Type("ada")
	if query.Peek() != "ada" || *changes < 2 {
		t.Errorf("query %q, changed %d", query.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Tap, sound.Select)
	was := *changes
	d.Set(DensityCompact)
	tt.Frame()
	if !tt.Checked("Compact") || *changes != was {
		t.Errorf("app's density: shown %v, changed %d", tt.Checked("Compact"), *changes)
	}
	th := ui.LightTheme()
	if DensityCompact.Pad(th) >= DensityDefault.Pad(th) || DensityRoomy.Pad(th) <= DensityDefault.Pad(th) {
		t.Error("densities out of order")
	}
	own := uitest.Open(t, func() {
		TableToolbar("x", query, d, TableToolbarOptions{Densities: [3]string{"Dicht", "Normal", "Weit"}})
	}, 900, 200)
	if !own.HasText("Dicht") || own.HasText("Compact") {
		t.Errorf("density copy not passed: %q", own.Texts())
	}
	rejects(t, "data: DensitySwitch needs a label and a known density", func() { DensitySwitch("x", ui.NewSignal(Density(9)), DensitySwitchOptions{}) })
}

// TestSpacing checks that a table's rows follow the theme's spacing.
func TestSpacing(t *testing.T) {
	high := func(spacing float32) float32 {
		th := *ui.LightTheme()
		th.Spacing = spacing
		tt := uitest.Open(t, func() {
			ui.Current().SetTheme(&th)
			SelectTable("People", nameAge, people, personID, ui.NewSet[string](), person.cell, SelectTableOptions{})
		}, 500, 300)
		return uitest.Find(t, tt, "Grace").Y - uitest.Find(t, tt, "Ada").Y
	}
	if a, b := high(4), high(8); b < a+12 {
		t.Errorf("rows %v apart at spacing 4, %v at 8", a, b)
	}
}
