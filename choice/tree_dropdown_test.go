package choice

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var drinks = []TreeItem{{"a", "Alpha", nil}, {"b", "Bravo", nil}, {"c", "Cocoa", nil}}

func TestTreeDropdownClipsItsRows(t *testing.T) {
	var long []TreeItem
	for i := range 40 {
		long = append(long, TreeItem{ID: fmt.Sprint(i), Label: fmt.Sprintf("Item %02d", i)})
	}
	sel := ui.NewSignal("0")
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Padding(100, 10), s.Align(s.Start)).Children(func() {
			TreeDropdown("Long", long, sel, TreeDropdownOptions{})
		})
	}, 300, 600)
	closed := tt.Image()
	openByKey(tt)
	// The panel ends by 440; its shadow by 480.
	clean := func(when string) {
		t.Helper()
		img := tt.Image()
		for y := range 600 {
			for x := range 300 {
				if (y < 90 || y >= 480) && img.RGBAAt(x, y) != closed.RGBAAt(x, y) {
					t.Fatalf("%s: paint outside the panel at %d,%d", when, x, y)
				}
			}
		}
	}
	clean("at the top")
	// Scrolling the list paints nothing on the trigger.
	label := func() (px []color.RGBA) {
		img := tt.Image()
		for y := 102; y < 130; y++ {
			for x := 15; x < 90; x++ {
				px = append(px, img.RGBAAt(x, y))
			}
		}
		return px
	}
	before := label()
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	clean("at the end")
	if !slices.Equal(before, label()) {
		t.Error("a row is painted over the trigger")
	}
	if a, ok := told(tt, ui.RoleTreeItem, "Item 39"); !ok || !a.Focused && !a.Selected {
		t.Errorf("End reaches %+v", a)
	}
}

func TestTreeDropdownSpaceAfterItemsDrop(t *testing.T) {
	items := ui.NewSignalFunc(drinks, nil)
	sel := ui.NewSignal("b")
	changes := 0
	tt := uitest.Open(t, func() {
		TreeDropdown("Pick", items, sel, TreeDropdownOptions{}).OnChange(func() { changes++ })
	}, 300, 400)
	openByKey(tt)
	tt.Key(0, ui.KeyDown)
	items.Set(drinks[:2])
	tt.Frame()
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if sel.Peek() != "b" || changes != 0 {
		t.Errorf("chose %q, %d changes", sel.Peek(), changes)
	}
}

func TestTreeDropdownKeepsTheOutsidePress(t *testing.T) {
	sel := ui.NewSignal("a")
	deleted := 0
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Gap(200), s.Align(s.Start)).Children(func() {
			TreeDropdown("Pick", drinks, sel, TreeDropdownOptions{})
			ui.Button("Delete").OnClick(func() { deleted++ })
		})
	}, 300, 400)
	openByKey(tt)
	r := uitest.Find(t, tt, "Delete")
	tt.ClickAt(r.Center())
	tt.Advance(time.Second)
	if a, _ := told(tt, ui.RolePopUpButton, "Pick"); a.Expanded || deleted != 0 {
		t.Fatalf("expanded %v, %d deletes", a.Expanded, deleted)
	}
	tt.ClickAt(r.Center())
	if deleted != 1 {
		t.Errorf("closed, %d deletes", deleted)
	}
}

func TestTreeDropdownPressDragRelease(t *testing.T) {
	sel := ui.NewSignal("b")
	changes := 0
	tt := uitest.Open(t, func() {
		TreeDropdown("Pick", drinks, sel, TreeDropdownOptions{}).OnChange(func() { changes++ })
	}, 300, 400)
	trigger := func() ui.AccessInfo {
		t.Helper()
		a, ok := told(tt, ui.RolePopUpButton, "Pick")
		if !ok {
			t.Fatal("no trigger")
		}
		return a
	}
	at := func(name string) ui.Point {
		t.Helper()
		a, ok := told(tt, ui.RoleTreeItem, name)
		if !ok {
			t.Fatal("no row " + name)
		}
		return a.Bounds.Center()
	}
	b := trigger().Bounds.Center()
	press := func() {
		tt.PressButton(b, 0, 1)
		tt.Advance(time.Second)
	}
	release := func(p ui.Point) {
		tt.MoveTo(p)
		tt.ReleaseButton(p, 0)
		tt.Advance(time.Second)
	}
	press()
	if !trigger().Expanded {
		t.Fatal("a press does not open")
	}
	if a, _ := told(tt, ui.RoleTreeItem, "Bravo"); !a.Focused {
		t.Errorf("opened by press, the choice %+v has no keys", a)
	}
	before := uitest.Baseline()
	release(at("Cocoa"))
	if a := trigger(); sel.Peek() != "c" || changes != 1 || a.Expanded || !a.Focused {
		t.Fatalf("drag chose %q, %d changes, trigger %+v", sel.Peek(), changes, a)
	}
	uitest.Cues(t, before, sound.Select)
	// A click opens and stays; the next closes.
	for _, want := range []bool{true, false} {
		press()
		release(b)
		if trigger().Expanded != want {
			t.Fatalf("after a click expanded %v, want %v", !want, want)
		}
	}
	// Space after a press and release opens too.
	press()
	release(b)
	press()
	release(b)
	tt.Key(0, ui.KeySpace)
	tt.Advance(time.Second)
	if !trigger().Expanded {
		t.Error("Space does not open after clicks")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	// Released off the rows: still open, and keys work after.
	press()
	release(ui.Point{X: 290, Y: 390})
	if !trigger().Expanded || sel.Peek() != "c" {
		t.Fatalf("released outside: expanded %v, chose %q", trigger().Expanded, sel.Peek())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !trigger().Expanded {
		t.Error("Enter does not open after a drag")
	}
}

func TestTreeDropdownDisabledIgnoresPress(t *testing.T) {
	sel := ui.NewSignal("a")
	tt := uitest.Open(t, func() { TreeDropdown("Pick", drinks, sel, TreeDropdownOptions{}).Disabled(true) }, 300, 400)
	a, ok := told(tt, ui.RolePopUpButton, "Pick")
	if !ok {
		t.Fatal("no trigger")
	}
	tt.PressButton(a.Bounds.Center(), 0, 1)
	tt.Advance(time.Second)
	if a, _ := told(tt, ui.RolePopUpButton, "Pick"); a.Expanded {
		t.Error("a disabled trigger opened")
	}
}

func TestTreeDropdownFoldedChoiceStartsAtAnEnd(t *testing.T) {
	tree := []TreeItem{{"d", "Docs", []TreeItem{{"a", "API", nil}}}, {"b", "Blog", nil}, {"n", "News", nil}}
	for _, c := range []struct {
		key  ui.Key
		want string
	}{{ui.KeyUp, "News"}, {ui.KeyDown, "Docs"}, {ui.KeyEnter, "Docs"}} {
		sel := ui.NewSignal("a")
		tt := uitest.Open(t, func() { TreeDropdown("Section", tree, sel, TreeDropdownOptions{}) }, 300, 400)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, c.key)
		tt.Advance(time.Second)
		if a, ok := told(tt, ui.RoleTreeItem, c.want); !ok || !a.Focused {
			t.Errorf("%v: %s is not focused", c.key, c.want)
		}
		// Reopening by Enter forgets the Up.
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		if a, ok := told(tt, ui.RoleTreeItem, "Docs"); !ok || !a.Focused {
			t.Errorf("%v: reopened off the first row", c.key)
		}
	}
}
