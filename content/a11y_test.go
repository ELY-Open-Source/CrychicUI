package content

import (
	"strconv"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDocSidebarTreeItems(t *testing.T) {
	current := ui.NewSignal("quick")
	changes := new(int)
	tt := open(t, func() { changes = edits(DocSidebar(sections(), current)) }, 400, 500)
	press := func(k ui.Key, name string, level int, open bool) {
		t.Helper()
		tt.Key(0, k)
		uitest.Rests(t, tt, "the key")
		for _, a := range tt.AccessAll() {
			if a.Focused {
				if a.Role != ui.RoleTreeItem || a.Name != name || a.Level != level || a.Expanded != open {
					t.Errorf("focus on %v %q level %d open %v; want %q level %d open %v", a.Role, a.Name, a.Level, a.Expanded, name, level, open)
				}
				return
			}
		}
		t.Errorf("no focus; want %q", name)
	}
	press(ui.KeyTab, "Getting started", 1, true)
	press(ui.KeyLeft, "Getting started", 1, false)
	press(ui.KeyRight, "Getting started", 1, true)
	press(ui.KeyRight, "Introduction", 2, false)
	press(ui.KeyDown, "Quickstart", 2, false)
	press(ui.KeyUp, "Introduction", 2, false)
	press(ui.KeyLeft, "Getting started", 1, true)
	press(ui.KeyEnd, "Kilns", 1, false)
	press(ui.KeyHome, "Getting started", 1, true)
	press(ui.KeyDown, "Introduction", 2, false)
	press(ui.KeyEnter, "Introduction", 2, false)
	if current.Peek() == "quick" {
		t.Error("Enter opens no page")
	}
	changed(t, changes, 3)
}

func TestDocSidebarKeysReachUnmadeRows(t *testing.T) {
	var many []DocSection
	for i := range 40 {
		n := strconv.Itoa(i)
		many = append(many, DocSection{ID: "s" + n, Title: "Section " + n, Icon: "flame", Pages: []Page{{"p" + n, "Page " + n}}})
	}
	tt := open(t, func() { DocSidebar(many, ui.NewSignal("p0")).Style(s.Height(160)) }, 400, 200)
	focused := func(when, name string) {
		t.Helper()
		uitest.Rests(t, tt, when)
		for _, a := range tt.AccessAll() {
			if a.Focused {
				if a.Name != name {
					t.Errorf("%s: focus on %q, want %q", when, a.Name, name)
				}
				return
			}
		}
		t.Errorf("%s: no focus, want %q", when, name)
	}
	tt.Key(0, ui.KeyTab)
	focused("Tab", "Section 0")
	if _, ok := tt.Find("Section 39"); ok {
		t.Fatal("the last row is made at once")
	}
	tt.Key(0, ui.KeyEnd)
	focused("End", "Section 39")
	tt.Key(0, ui.KeyHome)
	focused("Home", "Section 0")
	// Wheeled away, the next row is not made.
	tt.SendScroll(ui.Point{X: 200, Y: 100}, ui.ScrollEvent{DY: 5000})
	uitest.Rests(t, tt, "the wheel")
	if _, ok := tt.Find("Page 0"); ok {
		t.Fatal("the next row is still made")
	}
	tt.Key(0, ui.KeyDown)
	focused("Down", "Page 0")
}
