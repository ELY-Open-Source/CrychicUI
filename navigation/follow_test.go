package navigation

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/egoist/mygo/ui"
)

func TestRenamesShow(t *testing.T) {
	path := ui.NewSignalFunc(crumbs("Home", "Work", "Notes"), slices.Equal)
	tt := open(t, func() { Crumbs("Path", path, func(string) {}, CrumbsOptions{}) }, 500, 100)
	path.Set(crumbs("Home", "Play", "Notes"))
	uitest.Rests(t, tt, "Crumbs")
	if !tt.HasText("Play") || tt.HasText("Work") {
		t.Errorf("Crumbs show %q", tt.Texts())
	}
	files := ui.NewSignalFunc([]Tab{{"a", "A"}, {"b", "B"}}, slices.Equal)
	tf := open(t, func() { ClosableTabs("Files", files, ui.NewSignal("a"), ClosableTabsOptions{}) }, 500, 100)
	files.Set([]Tab{{"a", "A"}, {"b", "Bee"}})
	uitest.Rests(t, tf, "ClosableTabs")
	if !tf.HasExactText("Bee") || tf.HasExactText("B") {
		t.Errorf("ClosableTabs show %q", tf.Texts())
	}
	uitest.Click(t, tf, "Close Bee")
	if len(files.Peek()) != 1 {
		t.Errorf("Close Bee left %v", files.Peek())
	}
}

func TestLeafTurnsFolder(t *testing.T) {
	list := ui.NewSignalFunc([]Node{{"Guides", nil}}, func(a, b []Node) bool { return false })
	chosen, folders := ui.NewSignal(""), ui.NewSet[string]()
	tt := open(t, func() { NavTree("Docs", list, chosen, folders) }, 400, 300)
	list.Set([]Node{{"Guides", []Node{{"Install", nil}}}})
	uitest.Rests(t, tt, "filled")
	uitest.Click(t, tt, "Guides")
	uitest.Rests(t, tt, "opened")
	if chosen.Peek() != "" || !folders.PeekHas("Guides") || !tt.HasText("Install") {
		t.Errorf("chose %q, open %v, %q", chosen.Peek(), folders.PeekKeys(), tt.Texts())
	}
}
