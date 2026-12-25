package layout

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// refusing is a workspace whose caller takes every edit back.
func refusing(t *testing.T, l WorkspaceLayout) *dock {
	d := &dock{layout: ui.NewSignalFunc(l, WorkspaceLayout.Equal)}
	panels := offered(nil)
	d.Tester = uitest.Open(t, func() {
		Workspace("Project", panels, d.layout).Style(s.Width(900), s.Height(600)).OnChange(func() {
			d.heard++
			d.layout.Set(l)
		})
	}, 900, 600)
	d.settle()
	return d
}

func (d *dock) refused(t *testing.T, heard int, panel string, want ...string) {
	t.Helper()
	d.settle()
	d.shows(t, want...)
	if _, ok := d.AccessByRole(ui.RoleTabPanel, panel); !ok || d.heard != heard {
		t.Errorf("heard %d, panels %q", d.heard, d.panels())
	}
}

func TestWorkspaceRefusedPickStaysPut(t *testing.T) {
	d := refusing(t, three())
	for heard := 1; heard <= 2; heard++ {
		uitest.Click(t, d.Tester, "Search")
		d.refused(t, heard, "Files", "Files* Search", "Editor* Preview", "Terminal*")
	}
}

func TestWorkspaceRefusedCloseStaysPut(t *testing.T) {
	want := []string{"Files Search* Editor"}
	d := refusing(t, WorkspaceLayout{Panels: []string{"files", "search", "editor"}, Active: "search"})
	for i, name := range []string{"Files", "Search", "Editor"} {
		tab := d.tab(t, name)
		d.ClickAt(ui.Point{X: tab.X + tab.W - 14, Y: tab.Y + tab.H/2})
		d.refused(t, i+1, "Search", want...)
	}
}

func TestWorkspaceRefusedResizeStaysPut(t *testing.T) {
	d := refusing(t, three())
	was := d.box(t, ui.RoleTabPanel, "Files")
	var split ui.Rect
	for _, a := range d.AccessAll() {
		if a.Role == ui.RoleSplitter && a.Bounds.H > a.Bounds.W {
			split = a.Bounds
		}
	}
	from := ui.Point{X: split.Center().X + 2, Y: split.Y + 100}
	d.Drag(from, ui.Point{X: from.X + 90, Y: from.Y})
	d.settle()
	if got := d.box(t, ui.RoleTabPanel, "Files"); d.heard == 0 || got != was {
		t.Errorf("heard %d, files %v, was %v", d.heard, got, was)
	}
}

func TestWorkspaceRefusedCloseKeepsTheField(t *testing.T) {
	for _, l := range []WorkspaceLayout{three(), {Panels: []string{"terminal", "files"}}} {
		d := refusing(t, l)
		uitest.Click(t, d.Tester, "Terminal note")
		tab := d.tab(t, "Terminal")
		d.ClickAt(ui.Point{X: tab.X + tab.W - 14, Y: tab.Y + tab.H/2})
		d.settle()
		d.holds(t, "Terminal note")
		// A later new shape takes no focus.
		d.layout.Set(WorkspaceLayout{First: leaf("terminal"), Second: leaf("editor")})
		d.settle()
		if d.Focused("Terminal") || d.Focused("Editor") {
			t.Error("a refused close moved the focus later")
		}
	}
}

func TestWorkspaceRejectsUnknownAnywhere(t *testing.T) {
	panels := offered(nil)
	split := func(change func(*WorkspaceLayout)) WorkspaceLayout {
		l := three()
		change(&l)
		return l
	}
	for _, bad := range []WorkspaceLayout{
		{Panels: []string{"files"}, Active: "gone"},
		split(func(l *WorkspaceLayout) { l.Panels = []string{"gone"} }),
		split(func(l *WorkspaceLayout) { l.Active = "gone" }),
		split(func(l *WorkspaceLayout) { l.Second.Second.Active = "gone" }),
	} {
		unknown(t, func() {
			ui.NewTester(func() { Workspace("Project", panels, ui.NewSignalFunc(bad, WorkspaceLayout.Equal)) }, 900, 600).Close()
		})
		l := ui.NewSignalFunc(three(), WorkspaceLayout.Equal)
		tt := ui.NewTester(func() { Workspace("Project", panels, l) }, 900, 600)
		unknown(t, func() {
			l.Set(bad)
			tt.Frame()
		})
		tt.Close()
	}
}
