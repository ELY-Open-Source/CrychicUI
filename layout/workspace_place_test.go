package layout

import (
	"slices"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWorkspaceWideContentLeavesTheDivider(t *testing.T) {
	l := ui.NewSignalFunc(WorkspaceLayout{First: leaf("wide"), Second: leaf("other")}, WorkspaceLayout.Equal)
	wide := func() { ui.Box().Style(s.Size(2000, 200), s.NoShrink(true)).OnClick(func() {}) }
	panels := []WorkspacePanel{{ID: "wide", Title: "Wide", Content: wide}, {ID: "other", Title: "Other", Content: none}}
	d := &dock{layout: l, Tester: docks(t, panels, l)}
	d.settle()
	split := d.box(t, ui.RoleSplitter, "Divider")
	from := ui.Point{X: split.Center().X - 2, Y: split.Y + 100}
	d.Drag(from, ui.Point{X: from.X + 90, Y: from.Y})
	d.settle()
	if got := l.Peek().Percent; got < 55 {
		t.Errorf("percent %v, the content took the handle", got)
	}
}

func docks(t *testing.T, panels []WorkspacePanel, l *ui.Signal[WorkspaceLayout]) *ui.Tester {
	return uitest.Open(t, func() { Workspace("Project", panels, l).Style(s.Height(600)) }, 900, 600)
}

func TestWorkspaceContentFollowsADirectionSwitch(t *testing.T) {
	dir := ui.NewSignal(ui.LeftToRight)
	l := ui.NewSignalFunc(WorkspaceLayout{First: leaf("files"), Second: leaf("editor")}, WorkspaceLayout.Equal)
	panels := offered(nil)
	d := &dock{layout: l, Tester: uitest.Open(t, func() {
		col := ui.Column()
		ui.Effect(func() { col.Direction(dir.Get()) })
		col.Children(func() { Workspace("Project", panels, l).Style(s.Height(500)) })
	}, 900, 600)}
	d.settle()
	dir.Set(ui.RightToLeft)
	d.settle()
	tab, body := d.tab(t, "Files"), d.box(t, ui.RoleTabPanel, "Files")
	if tab.X < 450 || body.X < 450 {
		t.Errorf("tab %v, content %v, want both on the right", tab, body)
	}
}

func TestWorkspaceEmptiedBodyHidesItsPanel(t *testing.T) {
	for _, spacing := range []float32{5, 8} {
		l := ui.NewSignalFunc(WorkspaceLayout{Vertical: true, First: leaf("editor"), Second: leaf("terminal")},
			WorkspaceLayout.Equal)
		var theme func(*ui.Theme)
		panels := offered(nil)
		d := &dock{layout: l, Tester: uitest.Open(t, func() {
			theme = ui.Current().SetTheme
			Workspace("Project", panels, l).Style(s.Height(600))
		}, 900, 600)}
		d.settle()
		spaced(d.Tester, theme, spacing)
		d.settle()
		split := d.box(t, ui.RoleSplitter, "Divider")
		from := ui.Point{X: split.X + 100, Y: split.Center().Y}
		d.Drag(from, ui.Point{X: from.X, Y: 599})
		d.settle()
		if got := d.panels(); !slices.Equal(got, []string{"Editor"}) {
			t.Errorf("spacing %v: panels %q, want the editor alone", spacing, got)
		}
		if d.Click("Terminal note") == nil {
			t.Errorf("spacing %v: the emptied panel takes clicks", spacing)
		}
		// A remade group whose body starts empty stays hidden.
		l.Set(l.Peek().Activate("editor").Move("files", "editor", 0))
		l.Set(WorkspaceLayout{Vertical: true, Percent: l.Peek().Percent, First: l.Peek().First,
			Second: &WorkspaceLayout{First: leaf("terminal"), Second: leaf("search")}})
		d.settle()
		if got := d.panels(); !slices.Equal(got, []string{"Files"}) {
			t.Errorf("spacing %v: panels %q after a remake", spacing, got)
		}
	}
}

// Off the origin, unlaid and empty bodies still differ.
func TestWorkspaceRemadeContentKeepsTheTyping(t *testing.T) {
	d := &dock{layout: ui.NewSignalFunc(three(), WorkspaceLayout.Equal)}
	panels := offered(nil)
	d.Tester = uitest.Open(t, uitest.Padded(func() {
		ui.Text("Above")
		Workspace("Project", panels, d.layout).Style(s.Height(500))
	}), 900, 600)
	d.settle()
	uitest.Click(t, d.Tester, "Editor note")
	d.Type("kept")
	d.layout.Set(d.layout.Peek().Close("files").Close("search"))
	d.settle()
	if !d.Focused("Editor note") {
		t.Error("the field lost the focus")
	}
	d.Type(" on")
	d.settle()
	if note, _ := d.AccessByRole(ui.RoleTextField, "Editor note"); note.Value != "kept on" {
		t.Errorf("note %q", note.Value)
	}
}
