package data

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

func TestCheckTreeNewNodesByKeys(t *testing.T) {
	for _, k := range []ui.Key{ui.KeySpace, ui.KeyEnter} {
		nodes := list(Node{"a", "Apple", nil}, Node{"b", "Banana", nil})
		checked := ui.NewSet[string]()
		changes, changed := count()
		tt := uitest.Open(t, func() { CheckTree("Food", nodes, checked).OnChange(changed) }, 400, 400)
		press(t, tt, ui.KeyTab)
		nodes.Set([]Node{{"c", "Cherry", nil}, {"d", "Date", nil}})
		uitest.Rests(t, tt, "the new nodes")
		before := uitest.Baseline()
		press(t, tt, k)
		if !checked.PeekHas("c") || checked.PeekLen() != 1 || *changes != 1 {
			t.Errorf("%v ticks %v, changes %d", k, checked.PeekKeys(), *changes)
		}
		uitest.Cues(t, before, sound.Toggle)
		clean(t, tt)
	}
}

func TestDirTreeClearedChoiceKeepsKeys(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, nil}, {"p", "Photos", 1, nil}}
	chosen := ui.NewSignal("p")
	tt := uitest.Open(t, func() { DirTree("Folders", dirs, ui.NewSet[string](), chosen, DirTreeOptions{}) }, 400, 400)
	press(t, tt, ui.KeyTab)
	chosen.Set("")
	uitest.Rests(t, tt, "the clearing")
	press(t, tt, ui.KeyEnter)
	if chosen.Peek() != "p" {
		t.Errorf("Enter after clearing chose %q", chosen.Peek())
	}
	clean(t, tt)
}

func TestDirTreeFoldedChoiceKeepsKeys(t *testing.T) {
	dirs := []Dir{{"p", "Photos", 1, nil}, {"d", "Documents", 2, []Dir{{"w", "Work", 1, []Dir{{"i", "Invoices", 1, nil}}}}}}
	for _, late := range []bool{false, true} {
		open, chosen := ui.NewSet[string](), ui.NewSignal("i")
		if late {
			chosen.Set("")
		}
		changes, changed := count()
		tt := uitest.Open(t, func() { DirTree("Folders", dirs, open, chosen, DirTreeOptions{}).OnChange(changed) }, 400, 400)
		press(t, tt, ui.KeyTab)
		chosen.Set("i")
		uitest.Rests(t, tt, "the choice")
		if open.PeekLen() != 0 || *changes != 0 {
			t.Errorf("late %v: the choice opened %v, changes %d", late, open.PeekKeys(), *changes)
		}
		press(t, tt, ui.KeyRight)
		if !open.PeekHas("d") || *changes != 1 {
			t.Errorf("late %v: Right opens %v, changes %d", late, open.PeekKeys(), *changes)
		}
		clean(t, tt)
	}
}

func TestDirTreeSpaceChooses(t *testing.T) {
	dirs := []Dir{{"d", "Documents", 2, nil}, {"p", "Photos", 1, nil}}
	chosen := ui.NewSignal("")
	changes, changed := count()
	tt := uitest.Open(t, func() { DirTree("Folders", dirs, ui.NewSet[string](), chosen, DirTreeOptions{}).OnChange(changed) }, 400, 400)
	press(t, tt, ui.KeyTab)
	press(t, tt, ui.KeyDown)
	before := uitest.Baseline()
	press(t, tt, ui.KeySpace)
	if chosen.Peek() != "p" || *changes != 1 || !item(t, tt, "Photos").Selected {
		t.Errorf("Space chose %q, changes %d", chosen.Peek(), *changes)
	}
	uitest.Cues(t, before, sound.Select)
	clean(t, tt)
}

func TestCheckTreeArrowClickFolds(t *testing.T) {
	checked := ui.NewSet[string]()
	nodes := []Node{{"f", "Fruit", []Node{{"a", "Apple", nil}}}}
	tt := uitest.Open(t, func() { CheckTree("Food", nodes, checked) }, 400, 400)
	for _, open := range []bool{false, true} {
		r := item(t, tt, "Fruit").Bounds
		// The fold leads the row, 16 wide.
		tt.ClickAt(ui.Point{X: r.X + 8, Y: r.Y + r.H/2})
		uitest.Rests(t, tt, "the click")
		if a := item(t, tt, "Fruit"); a.Expanded != open || checked.PeekLen() != 0 {
			t.Errorf("arrow click: open %v, want %v, ticked %v", a.Expanded, open, checked.PeekKeys())
		}
	}
	clean(t, tt)
}
