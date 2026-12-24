package navigation

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

var site = []Node{{"Guides", []Node{{"Install", nil}, {"Deploy", nil}}}, {"Changelog", nil}}

func TestNavTreeAndFileNav(t *testing.T) {
	ran := 0
	for name, build := range map[string]func(*ui.Signal[string], *ui.Set[string]) ui.Element{
		"NavTree": func(s *ui.Signal[string], o *ui.Set[string]) ui.Element { return NavTree("Docs", site, s, o) },
		"FileNav": func(s *ui.Signal[string], o *ui.Set[string]) ui.Element { return FileNav("Docs", site, s, o) },
	} {
		ran++
		chosen, folders, changed := ui.NewSignal(""), ui.NewSet[string](), 0
		tt := open(t, func() { build(chosen, folders).OnChange(tally(&changed)) }, 400, 400)
		if tt.HasText("Install") {
			t.Fatalf("%s: closed folder shows children", name)
		}
		before := uitest.Baseline()
		uitest.Click(t, tt, "Guides")
		if !tt.HasText("Install") || !moving(tt) || !folders.PeekHas("Guides") || changed != 1 {
			t.Fatalf("%s: did not open: %v, changed %d, %q", name, folders.PeekKeys(), changed, tt.Texts())
		}
		uitest.Rests(t, tt, name)
		uitest.Click(t, tt, "Deploy")
		if chosen.Peek() != "Guides/Deploy" || changed != 2 {
			t.Errorf("%s: chose %q, changed %d", name, chosen.Peek(), changed)
		}
		leaf := sound.Tap
		if name == "FileNav" {
			leaf = sound.Select
		}
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyUp)
		if chosen.Peek() != "Guides/Deploy" || changed != 2 {
			t.Errorf("%s: moving the focus chose %q, changed %d", name, chosen.Peek(), changed)
		}
		tt.Key(0, ui.KeyLeft)
		uitest.Settles(t, tt, "closing")
		if tt.HasText("Install") || folders.PeekHas("Guides") || changed != 3 {
			t.Errorf("%s: Left did not close the folder: %v, changed %d", name, folders.PeekKeys(), changed)
		}
		uitest.Cues(t, before, sound.Toggle, leaf, sound.Toggle)
		tt.Key(0, ui.KeyEnter)
		uitest.Rests(t, tt, "Enter")
		if !folders.PeekHas("Guides") || !tt.HasText("Install") || changed != 4 {
			t.Errorf("%s: Enter did not open the folder", name)
		}
		folders.Clear()
		uitest.Rests(t, tt, "from outside")
		if tt.HasText("Install") || changed != 4 {
			t.Errorf("%s from outside: %q, changed %d", name, tt.Texts(), changed)
		}
	}
	if ran != 2 {
		t.Errorf("ran %d cases", ran)
	}
	panics(t, `navigation: NavTree labels must be present, slash-free and unique among siblings: "A"`, func() {
		NavTree("x", []Node{{"A", nil}, {"A", nil}}, ui.NewSignal(""), ui.NewSet[string]())
	})
	for label, want := range map[string]string{"main.go": "file-code", "notes.md": "file-text", "logo.svg": "file-image", "LICENSE": "file"} {
		if got := fileIcon(Node{Label: label}, false); got != want {
			t.Errorf("fileIcon(%s) = %s", label, got)
		}
	}
	if fileIcon(Node{Label: "src", Children: []Node{}}, true) != "folder-open" {
		t.Error("an open folder is not folder-open")
	}
}

func TestAccordionNav(t *testing.T) {
	gs := []LinkGroup{{"account", "Account", []string{"Profile", "Security"}}, {"billing", "Billing", []string{"Plans", "Invoices"}}}
	var picked [2]string
	opened, changed := ui.NewSignal("account"), 0
	tt := open(t, func() {
		AccordionNav("Settings", gs, func(g, l string) { picked = [2]string{g, l} }, opened).OnChange(tally(&changed))
	}, 400, 400)
	if !tt.HasText("Profile") || tt.HasText("Plans") {
		t.Fatalf("first group should open: %q", tt.Texts())
	}
	before := uitest.Baseline()
	uitest.Click(t, tt, "Billing")
	uitest.Settles(t, tt, "AccordionNav")
	if !tt.HasText("Plans") || tt.HasText("Profile") || opened.Peek() != "billing" || changed != 1 {
		t.Errorf("one at a time: open %q, changed %d, %q", opened.Peek(), changed, tt.Texts())
	}
	uitest.Click(t, tt, "Invoices")
	if picked != [2]string{"billing", "Invoices"} || changed != 1 {
		t.Errorf("picked %v, changed %d", picked, changed)
	}
	uitest.Cues(t, before, sound.Toggle, sound.Tap)
	opened.Set("")
	uitest.Rests(t, tt, "from outside")
	if tt.HasText("Plans") || changed != 1 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: AccordionNav "x" needs an open group or -1`, func() { AccordionNav("x", gs, func(string, string) {}, ui.NewSignal("none")) })
}

func TestDrilldown(t *testing.T) {
	menu := []Node{{"Settings", []Node{{"Privacy", nil}, {"Sound", nil}}}, {"Help", nil}}
	chosen, changed, trail := "", 0, ui.NewSignalFunc([]string(nil), slices.Equal)
	choose := func(path string) { chosen = path }
	tt := open(t, func() { Drilldown("Menu", menu, choose, trail, DrilldownOptions{}).OnChange(tally(&changed)) }, 400, 400)
	before := uitest.Baseline()
	uitest.Click(t, tt, "Settings")
	if !moving(tt) || len(trail.Peek()) != 1 || changed != 1 {
		t.Errorf("down: slid %v, trail %v, changed %d", moving(tt), trail.Peek(), changed)
	}
	uitest.Rests(t, tt, "down")
	if !tt.HasText("Privacy") || tt.HasText("Help") {
		t.Fatalf("submenu %q", tt.Texts())
	}
	uitest.Click(t, tt, "Privacy")
	if chosen != "Settings/Privacy" {
		t.Errorf("chose %q", chosen)
	}
	uitest.Click(t, tt, "Back")
	uitest.Rests(t, tt, "up")
	if !tt.HasText("Help") || len(trail.Peek()) != 0 || changed != 2 {
		t.Errorf("back: trail %v, changed %d, %q", trail.Peek(), changed, tt.Texts())
	}
	uitest.Cues(t, before, sound.Tap, sound.Tap, sound.Tap)
	trail.Set([]string{"Settings"})
	uitest.Rests(t, tt, "from outside")
	if !tt.HasText("Privacy") || changed != 2 {
		t.Errorf("from outside: %q, changed %d", tt.Texts(), changed)
	}
	panics(t, `navigation: Drilldown "x" trail [Help] leads to no submenu`, func() {
		Drilldown("x", menu, choose, ui.NewSignalFunc([]string{"Help"}, slices.Equal), DrilldownOptions{})
	})
}
