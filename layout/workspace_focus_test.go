package layout

import (
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWorkspaceDeletingALoneTabKeepsTheKeyboard(t *testing.T) {
	d := docked(t, three())
	if err := d.Focus("Terminal"); err != nil {
		t.Fatal(err)
	}
	d.Key(0, ui.KeyDelete)
	d.settle()
	d.shows(t, "Files* Search", "Editor* Preview")
	if !d.Focused("Editor") {
		t.Error("the focus did not go to the group that took the room")
	}
	d.Key(0, ui.KeyRight)
	d.settle()
	d.shows(t, "Files* Search", "Editor Preview*")
}

func TestWorkspaceClosingByPointerLeavesTheFocus(t *testing.T) {
	d := docked(t, three())
	tab := d.tab(t, "Terminal")
	d.ClickAt(ui.Point{X: tab.X + tab.W - 14, Y: tab.Y + tab.H/2})
	d.settle()
	d.shows(t, "Files* Search", "Editor* Preview")
	if d.Focused("Editor") || d.Focused("Files") {
		t.Error("a click on the close button moved the focus")
	}
}

func (d *dock) focus(t *testing.T, name string) {
	t.Helper()
	if err := d.Focus(name); err != nil {
		t.Fatal(err)
	}
}

func (d *dock) holds(t *testing.T, name string) {
	t.Helper()
	if !d.Focused(name) {
		t.Errorf("%q lost the focus", name)
	}
}

func TestWorkspaceDraggedTabKeepsTheFocus(t *testing.T) {
	d := docked(t, three())
	// To a group after it, the shape unchanged.
	d.drag(t, "Files", after(d.tab(t, "Terminal")))
	d.shows(t, "Search*", "Editor* Preview", "Terminal Files*")
	d.holds(t, "Files")
	d.Key(0, ui.KeyDelete)
	d.settle()
	d.shows(t, "Search*", "Editor* Preview", "Terminal*")
	// To a group before it, which removes its own.
	d.drag(t, "Terminal", after(d.tab(t, "Search")))
	d.shows(t, "Search Terminal*", "Editor* Preview")
	d.holds(t, "Terminal")
	// To a group before it, the shape unchanged.
	d.drag(t, "Preview", after(d.tab(t, "Terminal")))
	d.shows(t, "Search Terminal Preview*", "Editor*")
	d.holds(t, "Preview")
}

func TestWorkspaceMoveFromOutsideKeepsTheFocus(t *testing.T) {
	for _, tc := range []struct{ panel, beside string }{{"files", "terminal"}, {"terminal", "files"}, {"preview", "search"}} {
		d := docked(t, three())
		title := strings.ToUpper(tc.panel[:1]) + tc.panel[1:]
		d.focus(t, title)
		d.layout.Set(d.layout.Peek().Move(tc.panel, tc.beside, 0))
		d.settle()
		d.holds(t, title)
	}
}

func TestWorkspaceRemadeGroupsKeepTheFocus(t *testing.T) {
	for _, name := range []string{"Terminal", "Editor", "Preview"} {
		d := docked(t, three())
		d.focus(t, name)
		d.layout.Set(d.layout.Peek().Close("files").Close("search"))
		d.settle()
		d.holds(t, name)
	}
	d := docked(t, WorkspaceLayout{First: leaf("files"), Second: &WorkspaceLayout{Vertical: true,
		First: leaf("editor", "preview"), Second: leaf("terminal")}})
	d.focus(t, "Terminal")
	files := d.tab(t, "Files")
	d.ClickAt(ui.Point{X: files.X + files.W - 14, Y: files.Y + files.H/2})
	d.settle()
	d.shows(t, "Editor* Preview", "Terminal*")
	d.holds(t, "Terminal")
}

func TestWorkspaceLateResizeLeavesTheFocus(t *testing.T) {
	height := ui.NewSignal(float32(30))
	d := &dock{layout: ui.NewSignalFunc(three(), WorkspaceLayout.Equal)}
	panels := offered(nil)
	d.Tester = uitest.Open(t, func() {
		ui.Button("Elsewhere")
		w := Workspace("Project", panels, d.layout)
		ui.Effect(func() { w.Style(s.Height(height.Get()), s.NoShrink(true)) })
	}, 900, 600)
	d.settle()
	d.focus(t, "Terminal")
	d.Key(0, ui.KeyDelete)
	d.settle()
	d.shows(t, "Files* Search", "Editor* Preview")
	d.holds(t, "Editor")
	d.focus(t, "Elsewhere")
	height.Set(400)
	d.settle()
	d.holds(t, "Elsewhere")
}

func TestWorkspaceClosingAFocusedPanelHandsOnTheFocus(t *testing.T) {
	for _, tc := range []struct{ closed, heir string }{{"Editor", "Preview"}, {"Terminal", "Editor"}} {
		d := docked(t, three())
		uitest.Click(t, d.Tester, tc.closed+" note")
		tab := d.tab(t, tc.closed)
		d.ClickAt(ui.Point{X: tab.X + tab.W - 14, Y: tab.Y + tab.H/2})
		d.settle()
		d.holds(t, tc.heir)
	}
}
