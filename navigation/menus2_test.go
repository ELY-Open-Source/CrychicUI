package navigation

import (
	"math"
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestIconToolbar(t *testing.T) {
	var used []string
	use := func(id string) { used = append(used, id) }
	groups := [][]NavItem{{{"b", "Bold", "bold"}, {"i", "Italic", "italic"}}, {{"l", "Link", "link"}}}
	tt := open(t, func() { IconToolbar("Format", groups, use) }, 400, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Link")
	uitest.Click(t, tt, "Italic")
	uitest.Click(t, tt, "Italic")
	if !slices.Equal(used, []string{"l", "i", "i"}) {
		t.Errorf("used %v", used)
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Tap)
	panics(t, `navigation: IconToolbar "x" group 0 is empty`, func() { IconToolbar("x", [][]NavItem{{}}, use) })
}

func TestDockBar(t *testing.T) {
	opened, changed := ui.NewSignal(""), 0
	apps := []NavItem{{"files", "Files", "folder"}, {"mail", "Mail", "mail"}}
	tt := open(t, func() { DockBar("Dock", apps, opened).OnChange(tally(&changed)) }, 400, 120)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Mail")
	if opened.Peek() != "mail" || changed != 1 {
		t.Errorf("opened %q, changed %d", opened.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Tap)
	panics(t, `navigation: DockBar "x" needs apps and an opened app or -1`, func() { DockBar("x", apps, ui.NewSignal("none")) })
}

// menuCase drives one menu: open, then pick.
type menuCase struct {
	name, trigger, pick string
	view                func() ui.Element
	pickCue             sound.Cue
	picked              func() bool
}

func TestMenusPick(t *testing.T) {
	apps, app := []NavItem{{"mail", "Mail", "mail"}, {"cal", "Calendar", "calendar"}}, ui.NewSignal("")
	spaces, space := []string{"Acme", "Globex"}, ui.NewSignal("Acme")
	langs, lang, item := []string{"English", "Deutsch"}, ui.NewSignal("English"), ""
	for _, m := range []menuCase{
		{"AppSwitcher", "Apps", "Calendar", nil, sound.Select, func() bool { return app.Peek() == "cal" }},
		{"WorkspaceSwitcher", "Workspace", "Globex", nil, sound.Select, func() bool { return space.Peek() == "Globex" }},
		{"AccountNav", "Ada Lovelace", "Sign out", nil, sound.Tap, func() bool { return item == "Sign out" }},
		{"LanguageMenu", "Language", "Deutsch", nil, sound.Select, func() bool { return lang.Peek() == "Deutsch" }},
	} {
		shown, changed, heard := ui.NewSignal(false), 0, false
		m.view = map[string]func() ui.Element{
			"AppSwitcher":       func() ui.Element { return AppSwitcher("Apps", apps, app, shown) },
			"WorkspaceSwitcher": func() ui.Element { return WorkspaceSwitcher("Workspace", spaces, space, shown) },
			"AccountNav": func() ui.Element {
				return AccountNav("Ada Lovelace", nil, []string{"Profile", "Sign out"}, func(l string) { item = l }, shown)
			},
			"LanguageMenu": func() ui.Element { return LanguageMenu("Language", langs, lang, shown) },
		}[m.name]
		tt := open(t, func() { m.view().OnChange(func() { changed++; heard = m.picked() }) }, 500, 400)
		before := uitest.Baseline()
		uitest.Click(t, tt, m.trigger)
		if changed != 1 || !shown.Peek() || !tt.HasText(m.pick) {
			t.Fatalf("%s: open changed %d, %q", m.name, changed, tt.Texts())
		}
		uitest.Click(t, tt, m.pick)
		uitest.Settles(t, tt, m.name)
		if !m.picked() || !heard || shown.Peek() || changed != 2 {
			t.Errorf("%s: pick not reported, heard %v, open %v, changed %d", m.name, heard, shown.Peek(), changed)
		}
		uitest.Cues(t, before, sound.Open, m.pickCue)
	}
	tw := open(t, func() { WorkspaceSwitcher("W", spaces, space, ui.NewSignal(false)) }, 300, 100)
	if !tw.HasText("Globex") {
		t.Error("the trigger does not show the picked workspace")
	}
	space.Set("Acme")
	tw.Frame()
	if !tw.HasText("Acme") {
		t.Error("the trigger does not follow the workspace")
	}
}

func TestSortMenu(t *testing.T) {
	key, desc, shown, changed := ui.NewSignal("Name"), ui.NewSignal(false), ui.NewSignal(false), 0
	tt := open(t, func() {
		SortMenu("Sort", []string{"Name", "Date"}, key, desc, shown, SortMenuOptions{}).OnChange(tally(&changed))
	}, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Sort")
	uitest.Click(t, tt, "Descending")
	if !desc.Peek() || shown.Peek() || !moving(tt) {
		t.Fatalf("desc %v, open %v, turning %v", desc.Peek(), shown.Peek(), moving(tt))
	}
	uitest.Rests(t, tt, "turned")
	uitest.Click(t, tt, "Sort")
	uitest.Click(t, tt, "Date")
	if key.Peek() != "Date" || shown.Peek() || changed != 4 {
		t.Errorf("key %q, open %v, changed %d", key.Peek(), shown.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Open, sound.Select, sound.Open, sound.Select)
}

func TestZoomControl(t *testing.T) {
	zoom, changed := ui.NewSignal(1.0), 0
	tt := open(t, func() { ZoomControl("Zoom", zoom, ZoomControlOptions{}).OnChange(tally(&changed)) }, 400, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Fit")
	uitest.Click(t, tt, "Zoom in")
	if zoom.Peek() != 1.25 || changed != 1 || !moving(tt) {
		t.Fatalf("zoom %v, changed %d, rolling %v", zoom.Peek(), changed, moving(tt))
	}
	uitest.Click(t, tt, "Zoom out")
	uitest.Click(t, tt, "Zoom out")
	uitest.Click(t, tt, "Fit")
	if zoom.Peek() != 1 {
		t.Errorf("zoom %v", zoom.Peek())
	}
	uitest.Cues(t, before, sound.Tick, sound.Tick, sound.Tick, sound.Tick)
	zoom.Set(2)
	tt.Frame()
	if !tt.HasExactText("200") || changed != 4 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	for _, z := range []float64{5, math.NaN()} {
		panics(t, `navigation: ZoomControl "x" needs a zoom inside a valid range`, func() { ZoomControl("x", ui.NewSignal(z), ZoomControlOptions{}) })
	}
	fit, fitChanges := ui.NewSignal(1.0), 0
	tf := open(t, func() { ZoomControl("Zoom", fit, ZoomControlOptions{FitTo: 0.9}).OnChange(tally(&fitChanges)) }, 400, 100)
	uitest.Click(t, tf, "Fit")
	uitest.Click(t, tf, "Fit")
	if fit.Peek() != 0.9 || fitChanges != 1 {
		t.Errorf("fit %v, changes %d", fit.Peek(), fitChanges)
	}
	panics(t, `navigation: ZoomControl "x" options must be finite`, func() { ZoomControl("x", ui.NewSignal(1.0), ZoomControlOptions{Step: math.Inf(1)}) })
}

func TestFilterBar(t *testing.T) {
	selected, changed := ui.NewSignalFunc([]string(nil), slices.Equal), 0
	tt := open(t, func() {
		FilterBar("Status", []string{"Open", "Closed"}, selected, FilterBarOptions{}).OnChange(tally(&changed))
	}, 500, 100)
	if tt.HasText("Clear all") {
		t.Fatal("clear shows with nothing selected")
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Open")
	if len(selected.Peek()) != 1 || !tt.HasText("Clear all") {
		t.Fatalf("selected %v, %q", selected.Peek(), tt.Texts())
	}
	uitest.Click(t, tt, "Clear all")
	uitest.Rests(t, tt, "cleared")
	if len(selected.Peek()) != 0 || tt.HasText("Clear all") || changed != 2 {
		t.Errorf("selected %v, changed %d, %q", selected.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Toggle, sound.Tap)
	selected.Set([]string{"Closed"})
	tt.Frame()
	if !tt.HasText("Clear all") || changed != 2 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
}

func TestViewSwitch(t *testing.T) {
	view, changed := ui.NewSignal("list"), 0
	tt := open(t, func() { ViewSwitch("View", view, ViewSwitchOptions{}).OnChange(tally(&changed)) }, 300, 100)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Board")
	if view.Peek() != "board" || changed != 1 {
		t.Errorf("view %q, changed %d", view.Peek(), changed)
	}
	uitest.Cues(t, before, sound.Select)
}
