package overlay

import (
	"fmt"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTourKeepsFocusInside(t *testing.T) {
	step, open, hits := ui.NewSignal("name"), ui.NewSignal(true), 0
	steps := []TourStep{{"name", "Name it", ""}, {"save", "Save it", ""}}
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(40), s.Gap(200)).Children(func() {
			a := block("Name field", 120, 32).OnClick(bump(&hits))
			b := block("Save button", 120, 32)
			Tour("Intro", []ui.Element{a, b}, steps, step, open, TourOptions{})
		})
	}, 600, 600)
	uitest.Rests(t, tt, "Tour")
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if step.Peek() != "save" || hits != 0 {
		t.Errorf("Tab, Enter: step %s, anchor pressed %d times", step.Peek(), hits)
	}
}

func TestPromptDialogTakesValueOnOpen(t *testing.T) {
	value, open := ui.NewSignal("old"), ui.NewSignal(false)
	tt := uitest.Open(t, func() { PromptDialog("Rename", value, open, PromptDialogOptions{}) }, 600, 400)
	value.Set("new")
	turn(tt, open, true)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value.Peek() != "new" || open.Peek() {
		t.Errorf("Enter wrote %q back, open %v", value.Peek(), open.Peek())
	}
}

func TestHeldEnterDoesNotConfirm(t *testing.T) {
	open, yes := ui.NewSignal(false), 0
	tt := uitest.Open(t, func() {
		ConfirmDialog("Publish?", "Everyone will see it.", open, ConfirmDialogOptions{OnAction: heard(&yes)})
	}, 600, 400)
	turn(tt, open, true)
	if err := tt.Focus("Confirm"); err != nil {
		t.Fatal(err)
	}
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Frame()
	if !open.Peek() || yes != 0 {
		t.Fatalf("a held Enter confirmed: open %v, yes %d", open.Peek(), yes)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if open.Peek() || yes != 1 {
		t.Errorf("a new Enter: open %v, yes %d", open.Peek(), yes)
	}
}

func TestContextMenuStaysInWindow(t *testing.T) {
	list := []MenuItem{{ID: "rename", Label: "Rename"}, {ID: "delete", Label: "Delete"}}
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() { ContextMenu("Canvas actions", block("Canvas", 600, 400), list, chosen, open) }, 600, 400)
	tt.RightClickAt(ui.Point{X: 590, Y: 390})
	uitest.Rests(t, tt, "corner menu")
	r := uitest.Find(t, tt, "Canvas actions")
	if r.X < 0 || r.Y < 0 || r.X+r.W > 600 || r.Y+r.H > 400 || r.W < 60 || r.H < 60 {
		t.Fatalf("menu at %+v, not whole inside the window", r)
	}
	tt.RightClickAt(ui.Point{X: 100, Y: 100})
	uitest.Rests(t, tt, "moved menu")
	if r := uitest.Find(t, tt, "Canvas actions"); !open.Peek() || r.X < 95 || r.X > 110 || r.Y < 95 || r.Y > 110 {
		t.Fatalf("right click again: open %v, menu at %+v", open.Peek(), r)
	}
	uitest.Click(t, tt, "Delete")
	if chosen.Peek() != "delete" || open.Peek() {
		t.Errorf("pick: chosen %q, open %v", chosen.Peek(), open.Peek())
	}
}

func TestSearchReachesEveryMatch(t *testing.T) {
	var commands []MenuItem
	for i := range 12 {
		commands = append(commands, MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprint("Open file ", i)})
	}
	commands = append(commands, MenuItem{ID: "last", Label: "Open"})
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() { CommandPalette("Commands", commands, chosen, open, CommandPaletteOptions{}) }, 600, 500)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("open")
	for range 12 {
		tt.Key(0, ui.KeyDown)
	}
	uitest.Rests(t, tt, "scrolled list")
	if r, ok := tt.Find("Open"); !ok || r.H < 20 || r.Y+r.H > 500 {
		t.Fatalf("last match not in view: %+v, found %v", r, ok)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "last" {
		t.Errorf("chose %q, want the last match", chosen.Peek())
	}
}

func TestSearchRevealsAfterFilter(t *testing.T) {
	var commands []MenuItem
	for i := range 40 {
		name := "Open file "
		if i >= 30 {
			name = "Save file "
		}
		commands = append(commands, MenuItem{ID: fmt.Sprint(i), Label: fmt.Sprint(name, i)})
	}
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() { CommandPalette("Commands", commands, chosen, open, CommandPaletteOptions{}) }, 600, 500)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	for range 30 {
		tt.Key(0, ui.KeyDown)
	}
	tt.Type("open")
	uitest.Rests(t, tt, "filtered list")
	if r, ok := tt.Find("Open file 0"); !ok || r.H < 20 {
		t.Fatalf("highlighted row hidden: %+v, found %v", r, ok)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "0" {
		t.Errorf("chose %q", chosen.Peek())
	}
}

func TestPaletteForgetsHighlight(t *testing.T) {
	commands := []MenuItem{{ID: "open", Label: "Open file"}, {ID: "save", Label: "Save file"}}
	chosen, open := ui.NewSignal(""), ui.NewSignal(false)
	tt := uitest.Open(t, func() { CommandPalette("Commands", commands, chosen, open, CommandPaletteOptions{}) }, 600, 500)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if chosen.Peek() != "open" {
		t.Errorf("reopened palette kept its highlight: chose %q", chosen.Peek())
	}
}
