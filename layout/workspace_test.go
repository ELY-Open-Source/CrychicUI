package layout

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func leaf(panels ...string) *WorkspaceLayout { return &WorkspaceLayout{Panels: panels} }

// three is two splits and three groups.
func three() WorkspaceLayout {
	return WorkspaceLayout{Percent: 40, First: leaf("files", "search"),
		Second: &WorkspaceLayout{Vertical: true, First: leaf("editor", "preview"), Second: leaf("terminal")}}
}

// offered gives every panel its own field and list.
func offered(made map[string]int) []WorkspacePanel {
	var out []WorkspacePanel
	for _, title := range []string{"Files", "Search", "Editor", "Preview", "Terminal"} {
		out = append(out, WorkspacePanel{ID: strings.ToLower(title), Title: title, Content: func() {
			if made != nil {
				made[title]++
			}
			draft := ui.NewSignal("")
			ui.TextInput(draft).Label(title + " note")
			ui.ScrollView().Label(title + " log").Style(s.Height(80)).Focusable().Children(func() {
				for i := range 30 {
					ui.Text(fmt.Sprintf("%s line %d", title, i))
				}
			})
		}})
	}
	return out
}

// dock shows a workspace and counts what its caller hears.
type dock struct {
	*ui.Tester
	layout *ui.Signal[WorkspaceLayout]
	made   map[string]int
	heard  int
}

func docked(t *testing.T, l WorkspaceLayout) *dock {
	d := &dock{layout: ui.NewSignalFunc(l, WorkspaceLayout.Equal), made: map[string]int{}}
	panels := offered(d.made)
	d.Tester = uitest.Open(t, func() {
		Workspace("Project", panels, d.layout).Style(s.Width(900), s.Height(600)).OnChange(func() { d.heard++ })
	}, 900, 600)
	d.settle()
	return d
}

// settle runs the frames that follow a new shape.
func (d *dock) settle() {
	for range 4 {
		d.Frame()
	}
}

// groups lists each tab list's tabs, the chosen starred.
func (d *dock) groups() []string {
	all := d.AccessAll()
	var out []string
	for _, list := range all {
		if list.Role != ui.RoleTabList {
			continue
		}
		var names []string
		for _, tab := range all {
			if tab.Role == ui.RoleTab && list.Bounds.Contains(tab.Bounds.Center()) {
				if tab.Checked || tab.Selected {
					tab.Name += "*"
				}
				names = append(names, tab.Name)
			}
		}
		out = append(out, strings.Join(names, " "))
	}
	return out
}

func (d *dock) shows(t *testing.T, want ...string) {
	t.Helper()
	if got := d.groups(); !slices.Equal(got, want) {
		t.Errorf("groups %q, want %q", got, want)
	}
}

// panels are the names of the tab panels told.
func (d *dock) panels() []string {
	var out []string
	for _, a := range d.AccessAll() {
		if a.Role == ui.RoleTabPanel {
			out = append(out, a.Name)
		}
	}
	return out
}

func (d *dock) box(t *testing.T, role ui.AccessRole, name string) ui.Rect {
	t.Helper()
	a, ok := d.AccessByRole(role, name)
	if !ok {
		t.Fatalf("no %q of role %v", name, role)
	}
	return a.Bounds
}

func (d *dock) tab(t *testing.T, name string) ui.Rect { return d.box(t, ui.RoleTab, name) }

// lift presses a tab and drags it over to.
func (d *dock) lift(t *testing.T, name string, to ui.Point) {
	t.Helper()
	from := d.tab(t, name).Center()
	d.Press(from, 0)
	d.MoveTo(ui.Point{X: from.X + 12, Y: from.Y})
	d.MoveTo(to)
}

func (d *dock) drag(t *testing.T, name string, to ui.Point) {
	t.Helper()
	d.lift(t, name, to)
	d.Release(to)
	d.settle()
}

// before and after flank a tab's middle.
func before(r ui.Rect) ui.Point { return ui.Point{X: r.X + 4, Y: r.Y + r.H/2} }
func after(r ui.Rect) ui.Point  { return ui.Point{X: r.X + r.W - 4, Y: r.Y + r.H/2} }

func TestWorkspaceShows(t *testing.T) {
	d := docked(t, three())
	d.shows(t, "Files* Search", "Editor* Preview", "Terminal*")
	if got, want := d.panels(), []string{"Files", "Editor", "Terminal"}; !slices.Equal(got, want) {
		t.Errorf("panels %q, want %q", got, want)
	}
	files, editor := d.box(t, ui.RoleTabPanel, "Files"), d.box(t, ui.RoleTabPanel, "Editor")
	terminal := d.box(t, ui.RoleTabPanel, "Terminal")
	if files.X > 10 || files.W < 340 || files.W > 360 || editor.X < files.X+files.W || terminal.Y < editor.Y+editor.H {
		t.Errorf("files %v editor %v terminal %v", files, editor, terminal)
	}
	splitters := 0
	for _, a := range d.AccessAll() {
		if a.Role == ui.RoleSplitter {
			splitters++
		}
	}
	if splitters != 2 {
		t.Errorf("%d splitters told, want 2", splitters)
	}
	uitest.Rests(t, d.Tester, "shown")
}

func TestWorkspacePicks(t *testing.T) {
	d := docked(t, three())
	cues := uitest.Baseline()
	uitest.Click(t, d.Tester, "Search")
	d.settle()
	d.shows(t, "Files Search*", "Editor* Preview", "Terminal*")
	uitest.Cues(t, cues, sound.Select)
	if d.heard != 1 || d.layout.Peek().First.Active != "search" || !slices.Contains(d.panels(), "Search") {
		t.Errorf("heard %d, layout %+v, panels %q", d.heard, *d.layout.Peek().First, d.panels())
	}
	d.Key(0, ui.KeyLeft)
	d.settle()
	d.shows(t, "Files* Search", "Editor* Preview", "Terminal*")
	if d.heard != 2 {
		t.Errorf("heard %d, want 2", d.heard)
	}
}

func TestWorkspaceDrags(t *testing.T) {
	d := docked(t, three())
	cues := uitest.Baseline()
	d.drag(t, "Search", before(d.tab(t, "Files")))
	d.shows(t, "Search* Files", "Editor* Preview", "Terminal*")
	d.drag(t, "Search", after(d.tab(t, "Files")))
	d.shows(t, "Files Search*", "Editor* Preview", "Terminal*")
	d.drag(t, "Files", before(d.tab(t, "Preview")))
	d.shows(t, "Search*", "Editor Files* Preview", "Terminal*")
	uitest.Cues(t, cues, sound.Drop, sound.Drop, sound.Drop)
	if d.heard != 3 {
		t.Errorf("heard %d, want 3", d.heard)
	}
	// The empty end of a list takes the tab last.
	list := d.tab(t, "Terminal")
	d.drag(t, "Editor", ui.Point{X: list.X + 300, Y: list.Y + list.H/2})
	d.shows(t, "Search*", "Files* Preview", "Terminal Editor*")
}

func TestWorkspaceEscapeGivesUpADrag(t *testing.T) {
	d := docked(t, three())
	was := d.layout.Peek()
	// Far right of the tabs, clear of the dragged copy.
	preview := d.tab(t, "Preview")
	gap := ui.Point{X: preview.X + preview.W, Y: preview.Y + preview.H/2}
	accent := ui.LightTheme().Resolve(ui.LightTheme().Accent)
	line := func() bool { return near(d.Image(), int(gap.X), int(gap.Y), accent) }
	to := ui.Point{X: gap.X + 200, Y: gap.Y}
	d.lift(t, "Files", to)
	d.settle()
	if !line() {
		t.Error("no insertion line at the end of the list")
	}
	d.Key(0, ui.KeyEscape)
	d.Release(to)
	d.MoveTo(ui.Point{X: 2, Y: 590})
	uitest.Rests(t, d.Tester, "given up")
	if !d.layout.Peek().Equal(was) || d.heard != 0 {
		t.Errorf("layout %+v, heard %d", d.layout.Peek(), d.heard)
	}
	if line() {
		t.Error("the insertion line stayed")
	}
}

func TestWorkspaceCloses(t *testing.T) {
	d := docked(t, three())
	cues := uitest.Baseline()
	files := d.tab(t, "Files")
	d.ClickAt(ui.Point{X: files.X + files.W - 14, Y: files.Y + files.H/2})
	d.settle()
	d.shows(t, "Search*", "Editor* Preview", "Terminal*")
	uitest.Cues(t, cues, sound.Close)
	// The lone tab takes its group, no sibling's choice.
	if err := d.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	d.Key(0, ui.KeyDelete)
	d.settle()
	d.shows(t, "Editor* Preview", "Terminal*")
	if d.heard != 2 || d.layout.Peek().First.Active != "" || !d.layout.Peek().Vertical {
		t.Errorf("heard %d, editors %+v", d.heard, *d.layout.Peek().First)
	}
}

func TestWorkspaceClosingALoneTabLeavesTheSibling(t *testing.T) {
	d := docked(t, WorkspaceLayout{First: leaf("files"),
		Second: &WorkspaceLayout{Panels: []string{"editor", "preview"}, Active: "preview"}})
	if err := d.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	d.Key(0, ui.KeyDelete)
	d.settle()
	d.shows(t, "Editor Preview*")
	if d.heard != 1 {
		t.Errorf("heard %d, want 1", d.heard)
	}
}

func TestWorkspaceResizes(t *testing.T) {
	d := docked(t, three())
	var split ui.Rect
	for _, a := range d.AccessAll() {
		if a.Role == ui.RoleSplitter && a.Bounds.H > a.Bounds.W {
			split = a.Bounds
		}
	}
	// Off the line: the handle overhangs the panes.
	from := ui.Point{X: split.Center().X + 2, Y: split.Y + 100}
	d.Drag(from, ui.Point{X: from.X + 90, Y: from.Y})
	d.settle()
	wide := d.box(t, ui.RoleTabPanel, "Files")
	if got := d.layout.Peek().Percent; got < 49 || got > 51 || d.heard == 0 || wide.W < 440 {
		t.Errorf("percent %v, heard %d, files %v", got, d.heard, wide)
	}
	heard := d.heard
	d.Key(0, ui.KeyRight)
	d.settle()
	if got := d.layout.Peek().Percent; got < 51 || got > 53 || d.heard != heard+1 {
		t.Errorf("after the arrow percent %v, heard %d", got, d.heard-heard)
	}
	if got := d.box(t, ui.RoleTabPanel, "Files"); got.W <= wide.W {
		t.Errorf("files stayed %v wide", got.W)
	}
}

func TestWorkspaceFollowsTheSignal(t *testing.T) {
	d := docked(t, three())
	d.layout.Set(WorkspaceLayout{Percent: 70, First: leaf("terminal", "files"), Second: leaf("preview")})
	d.settle()
	d.shows(t, "Terminal* Files", "Preview*")
	if got := d.box(t, ui.RoleTabPanel, "Terminal"); got.W < 610 || got.H < 500 {
		t.Errorf("terminal %v", got)
	}
	l := d.layout.Peek()
	l.Percent = 30
	d.layout.Set(l)
	d.settle()
	if got := d.box(t, ui.RoleTabPanel, "Terminal"); got.W > 280 {
		t.Errorf("terminal %v after 30 percent", got)
	}
	if d.heard != 0 {
		t.Errorf("heard %d, want 0", d.heard)
	}
	d.layout.Set(WorkspaceLayout{})
	d.settle()
	if got := d.panels(); len(got) != 0 {
		t.Errorf("panels %q after closing all", got)
	}
}

func TestWorkspaceRestores(t *testing.T) {
	d := docked(t, three())
	uitest.Click(t, d.Tester, "Preview")
	d.settle()
	saved, err := json.Marshal(d.layout.Peek())
	if err != nil {
		t.Fatal(err)
	}
	var back WorkspaceLayout
	if err := json.Unmarshal(saved, &back); err != nil {
		t.Fatal(err)
	}
	if !back.Equal(d.layout.Peek()) {
		t.Fatalf("%s restored as %+v", saved, back)
	}
	again := docked(t, back)
	again.shows(t, d.groups()...)
}

// state types and scrolls in the editor.
func (d *dock) state(t *testing.T) (line float32) {
	t.Helper()
	uitest.Click(t, d.Tester, "Editor note")
	d.Type("kept")
	log := uitest.Find(t, d.Tester, "Editor line 1")
	d.Scroll(log.Center(), 0, 60)
	uitest.Rests(t, d.Tester, "scrolled")
	return uitest.Find(t, d.Tester, "Editor line 5").Y - d.box(t, ui.RoleTabPanel, "Editor").Y
}

func (d *dock) kept(t *testing.T, line float32) {
	t.Helper()
	note, ok := d.AccessByRole(ui.RoleTextField, "Editor note")
	if !ok || note.Value != "kept" {
		t.Errorf("note %q after the move", note.Value)
	}
	now := uitest.Find(t, d.Tester, "Editor line 5").Y - d.box(t, ui.RoleTabPanel, "Editor").Y
	if now != line {
		t.Errorf("line at %v, was %v", now, line)
	}
	if d.made["Editor"] != 1 {
		t.Errorf("editor made %d times", d.made["Editor"])
	}
}

func TestWorkspaceMovedPanelKeepsItsState(t *testing.T) {
	d := docked(t, three())
	line := d.state(t)
	// To another group, the shape unchanged.
	d.drag(t, "Editor", after(d.tab(t, "Terminal")))
	d.shows(t, "Files* Search", "Preview*", "Terminal Editor*")
	d.kept(t, line)
	// A move that removes the group it left.
	d = docked(t, three())
	d.layout.Set(d.layout.Peek().Close("preview"))
	d.settle()
	line = d.state(t)
	d.drag(t, "Editor", after(d.tab(t, "Search")))
	d.shows(t, "Files Search Editor*", "Terminal*")
	d.kept(t, line)
}

func TestWorkspaceAtAnotherSpacing(t *testing.T) {
	layout := ui.NewSignalFunc(three(), WorkspaceLayout.Equal)
	var theme func(*ui.Theme)
	panels := offered(nil)
	tt := uitest.Open(t, func() {
		c := ui.Current()
		theme = c.SetTheme
		Workspace("Project", panels, layout).Style(s.Height(600))
	}, 900, 600)
	tt.Frame()
	tt.Frame()
	was, _ := tt.AccessByRole(ui.RoleTab, "Files")
	spaced(tt, theme, 8)
	tt.Frame()
	tab, _ := tt.AccessByRole(ui.RoleTab, "Files")
	body, _ := tt.AccessByRole(ui.RoleTabPanel, "Files")
	if tab.Bounds.H <= was.Bounds.H || body.Bounds.Y < tab.Bounds.Y+tab.Bounds.H {
		t.Errorf("tab %v was %v, body %v", tab.Bounds, was.Bounds, body.Bounds)
	}
}

// unknown checks the panic names the component and ID.
func unknown(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		const want = `layout: Workspace "Project" unknown panel ID "gone"`
		if got := fmt.Sprint(recover()); got != want {
			t.Errorf("panic %q, want %q", got, want)
		}
	}()
	fn()
}

func TestWorkspaceRejects(t *testing.T) {
	panels := offered(nil)
	signal := func(l WorkspaceLayout) *ui.Signal[WorkspaceLayout] {
		return ui.NewSignalFunc(l, WorkspaceLayout.Equal)
	}
	shown := func(ps []WorkspacePanel, l WorkspaceLayout) func() {
		return func() { Workspace("Project", ps, signal(l)) }
	}
	for _, tc := range []struct {
		want string
		view func()
	}{
		{`layout: Workspace "Project" requires non-nil layout`, func() { Workspace("Project", panels, nil) }},
		{`layout: Workspace "Project" requires at least one panel`, shown(nil, WorkspaceLayout{})},
		{`layout: Workspace "Project" requires at least one panel`, shown([]WorkspacePanel{}, WorkspaceLayout{})},
		{`layout: Workspace "Project" requires non-nil Content`, shown([]WorkspacePanel{{ID: "a"}}, WorkspaceLayout{})},
		{`layout: Workspace "Project" duplicate key files (keys must be unique)`, shown(append(panels, panels[0]), three())},
		{`layout: Workspace "Project" duplicate key files (keys must be unique)`,
			shown(panels, WorkspaceLayout{First: leaf("files"), Second: leaf("files")})},
		{`layout: Workspace "Project" requires non-nil Second`, shown(panels, WorkspaceLayout{First: leaf("files")})},
		{`layout: Workspace "Project" requires non-nil First`, shown(panels, WorkspaceLayout{Second: leaf("files")})},
		{`layout: Workspace "Project" Percent must be finite and non-negative`, shown(panels, WorkspaceLayout{Percent: -1})},
	} {
		rejects(t, tc.want, tc.view)
	}
	unknown(t, func() { ui.NewTester(shown(panels, *leaf("gone")), 100, 100).Close() })
	// A bad later value panics too.
	l := signal(three())
	tt := ui.NewTester(func() { Workspace("Project", panels, l) }, 900, 600)
	defer tt.Close()
	unknown(t, func() {
		l.Set(*leaf("gone"))
		tt.Frame()
	})
}

func TestWorkspaceTabsStayInTheirWorkspace(t *testing.T) {
	one := ui.NewSignalFunc(*leaf("files", "search"), WorkspaceLayout.Equal)
	two := ui.NewSignalFunc(*leaf("editor"), WorkspaceLayout.Equal)
	panels := offered(nil)
	d := &dock{Tester: uitest.Open(t, func() {
		for _, l := range []*ui.Signal[WorkspaceLayout]{one, two} {
			Workspace("Project", panels, l).Style(s.Height(300))
		}
	}, 600, 600)}
	d.settle()
	d.drag(t, "Files", after(d.tab(t, "Editor")))
	d.shows(t, "Files* Search", "Editor*")
}

func TestWorkspaceDragsRightToLeft(t *testing.T) {
	layout := ui.NewSignalFunc(*leaf("files", "search", "editor"), WorkspaceLayout.Equal)
	panels := offered(nil)
	d := &dock{Tester: uitest.Open(t, func() {
		ui.Column().Direction(ui.RightToLeft).Children(func() {
			Workspace("Project", panels, layout).Style(s.Height(300))
		})
	}, 600, 300)}
	d.settle()
	// Right of the first tab is before it.
	files := d.tab(t, "Files")
	d.drag(t, "Editor", ui.Point{X: files.X + files.W - 4, Y: files.Y + files.H/2})
	if got, want := layout.Peek().Panels, []string{"editor", "files", "search"}; !slices.Equal(got, want) {
		t.Errorf("panels %q, want %q", got, want)
	}
}
