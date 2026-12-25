package gallery

// Issue 3 audit: a TestA11y* per fault, subtests category/Name.

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/internal/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var a11yRoles = map[ui.AccessRole]string{
	ui.RoleGroup: "group", ui.RoleText: "text", ui.RoleButton: "button", ui.RoleLink: "link",
	ui.RoleCheckBox: "check box", ui.RoleSwitch: "switch", ui.RoleSlider: "slider", ui.RoleTextField: "text field",
	ui.RoleImage: "image", ui.RoleList: "list", ui.RoleListItem: "list item", ui.RoleDialog: "dialog",
	ui.RoleAlertDialog: "alert dialog", ui.RolePopup: "popup", ui.RoleTooltip: "tooltip", ui.RoleMenu: "menu",
	ui.RoleMenuItem: "menu item", ui.RoleMenuItemCheckBox: "menu check item", ui.RoleMenuItemRadio: "menu radio item",
	ui.RoleMenuButton: "menu button", ui.RolePopUpButton: "popup button", ui.RoleComboBox: "combo box",
	ui.RoleSeparator: "separator", ui.RoleTable: "table", ui.RoleRow: "row", ui.RoleCell: "cell",
	ui.RoleColumnHeader: "column header", ui.RoleRowHeader: "row header", ui.RoleTree: "tree",
	ui.RoleTreeItem: "tree item", ui.RoleGrid: "grid", ui.RoleTab: "tab", ui.RoleRadio: "radio",
	ui.RoleToggleButton: "toggle button", ui.RoleSplitter: "splitter", ui.RoleScroll: "scroll area",
}

func a11yRole(r ui.AccessRole) string {
	if n, ok := a11yRoles[r]; ok {
		return n
	}
	return fmt.Sprintf("role %d", r)
}

// a11yPage is one demo alone, as issue 3 measured it.
type a11yPage struct {
	tt   *ui.Tester
	logs []string
	box  ui.Element
}

func a11yOpen(t testing.TB, e Entry) *a11yPage {
	t.Helper()
	p := &a11yPage{}
	now := time.Date(2026, 3, 12, 10, 0, 0, 0, time.Local)
	p.tt = uitest.OpenAt(t, now, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			p.box = ui.Column().Style(s.Width(520))
			p.box.Children(func() { e.Demo(func(l string) { p.logs = append(p.logs, l) }) })
		})
	}, 900, 900)
	p.tt.SetDark(false)
	p.tt.Advance(2 * time.Second)
	return p
}

// key presses a key and lets what it starts finish.
func (p *a11yPage) key(mods ui.Modifiers, k ui.Key) {
	p.tt.Key(mods, k)
	p.tt.Advance(600 * time.Millisecond)
}

// a11ySame tells one element from another.
func a11ySame(a ui.AccessInfo) string {
	return fmt.Sprintf("%s %q at %.0f,%.0f", a11yRole(a.Role), a.Name, a.UnclippedBounds.X, a.UnclippedBounds.Y)
}

func (p *a11yPage) focus() (ui.AccessInfo, bool) {
	for _, a := range p.tt.AccessAll() {
		if a.Focused {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

func (p *a11yPage) focusKey() string {
	if a, ok := p.focus(); ok {
		return a11ySame(a)
	}
	return "nothing"
}

// a11yStop is the focus after tabs presses.
type a11yStop struct {
	tabs int
	on   ui.AccessInfo
}

// a11yStops walks one Tab cycle; untold stops have no info.
func a11yStops(t testing.TB, e Entry) []a11yStop {
	t.Helper()
	p := a11yOpen(t, e)
	var out []a11yStop
	seen := map[string]bool{}
	for n, untold := 1, 0; n <= 80 && untold < 8; n++ {
		p.key(0, ui.KeyTab)
		a, ok := p.focus()
		if !ok {
			untold++
			out = append(out, a11yStop{tabs: n})
			continue
		}
		untold = 0
		if seen[a11ySame(a)] {
			break
		}
		seen[a11ySame(a)] = true
		out = append(out, a11yStop{n, a})
	}
	return out
}

func a11yAt(t testing.TB, e Entry, s a11yStop) *a11yPage {
	t.Helper()
	p := a11yOpen(t, e)
	for range s.tabs {
		p.key(0, ui.KeyTab)
	}
	return p
}

var a11ySources = map[string]map[string]string{}

// a11yFile is the file that declares e's component.
func a11yFile(t testing.TB, e Entry) string {
	t.Helper()
	files, ok := a11ySources[e.Category]
	if !ok {
		files = map[string]string{}
		names, err := os.ReadDir("../" + e.Category)
		if err != nil {
			t.Fatal(err)
		}
		decl := regexp.MustCompile(`(?m)^func ([A-Z][A-Za-z0-9_]*)[\[(]`)
		for _, n := range names {
			if !strings.HasSuffix(n.Name(), ".go") || strings.HasSuffix(n.Name(), "_test.go") {
				continue
			}
			src, err := os.ReadFile("../" + e.Category + "/" + n.Name())
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range decl.FindAllStringSubmatch(string(src), -1) {
				files[m[1]] = e.Category + "/" + n.Name()
			}
		}
		a11ySources[e.Category] = files
	}
	f, ok := files[e.Name]
	if !ok {
		t.Fatalf("%s/%s: no file declares it", e.Category, e.Name)
	}
	return f
}

// a11yReport names the component, its file and what is missing.
func a11yReport(t testing.TB, e Entry) func(string, ...any) {
	t.Helper()
	file := a11yFile(t, e)
	said := map[string]bool{}
	why, gap := a11yGaps[t.Name()]
	if gap {
		// A closed gap must leave the list.
		t.Cleanup(func() {
			if len(said) == 0 {
				t.Errorf("%s passes, yet is listed as a gap: %s", t.Name(), why)
			}
		})
	}
	return func(format string, args ...any) {
		t.Helper()
		m := fmt.Sprintf("%s/%s (%s): ", e.Category, e.Name, file) + fmt.Sprintf(format, args...)
		if gap {
			said[m] = true
			t.Logf("known gap, %s: %s", why, m)
			return
		}
		if !said[m] {
			said[m] = true
			t.Error(m)
		}
	}
}

// a11yEach checks each picked entry; a panic fails.
func a11yEach(t *testing.T, pick func(Entry) bool, check func(*testing.T, Entry)) {
	t.Helper()
	ran := 0
	for _, e := range Entries() {
		if pick != nil && !pick(e) {
			continue
		}
		t.Run(e.Category+"/"+e.Name, func(t *testing.T) {
			ran++
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s/%s (%s): panics: %v", e.Category, e.Name, a11yFile(t, e), r)
				}
			}()
			check(t, e)
		})
	}
	if ran == 0 {
		t.Error("ran no case")
	}
}

// a11yListed fails for a listed name that no entry has.
func a11yListed(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if !slices.ContainsFunc(Entries(), func(e Entry) bool { return e.Category+"/"+e.Name == name }) {
			t.Errorf("listed %s is no entry", name)
		}
	}
}
