package gallery

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// a11yTrees show items that nest under items.
var a11yTrees = []string{
	"choice/TreeDropdown", "code/Variables", "content/DocSidebar", "data/CheckTree", "data/DirTree",
	"data/JSONTree", "devtools/Inspector", "devtools/StateTree", "files/MoveDialog", "navigation/NavTree",
	"navigation/FileNav",
}

// a11yTreeItems are the tree items the page tells.
func a11yTreeItems(p *a11yPage) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range p.tt.AccessAll() {
		if a.Role == ui.RoleTreeItem {
			out = append(out, a)
		}
	}
	return out
}

// Trees tell level and expanded; Left, Right work.
func TestA11yTrees(t *testing.T) {
	a11yListed(t, a11yTrees...)
	pick := func(e Entry) bool {
		if slices.Contains(a11yTrees, e.Category+"/"+e.Name) {
			return true
		}
		p := a11yOpen(t, e)
		defer p.tt.Close()
		_, tree := p.tt.AccessByRole(ui.RoleTree, "")
		return tree || len(a11yTreeItems(p)) > 0
	}
	a11yEach(t, pick, func(t *testing.T, e Entry) {
		report := a11yReport(t, e)
		// A dropdown's tree shows only once it is open.
		open := func() *a11yPage {
			if e.Name != "TreeDropdown" {
				return a11yOpen(t, e)
			}
			if found := a11yPopupsOf(t, e); len(found) > 0 {
				if p := found[0].open(t, e); p != nil {
					return p
				}
			}
			report("no key on a Tab stop opens the tree")
			return a11yOpen(t, e)
		}
		a11yCheckTree(open(), report)
		a11yTreeKeys(open(), e.Name == "TreeDropdown", report)
	})
}

func a11yCheckTree(p *a11yPage, report func(string, ...any)) {
	tree, ok := p.tt.AccessByRole(ui.RoleTree, "")
	switch {
	case !ok:
		report("no element of role tree")
	case tree.Name == "":
		report("the tree has no accessible name")
	}
	items := a11yTreeItems(p)
	if len(items) == 0 {
		report("no element of role tree item")
		return
	}
	nested, expandable := false, false
	for i, a := range items {
		if a.Name == "" || a.Level < 1 {
			report("tree item %d is named %q at level %d; it needs a name and a level", i+1, a.Name, a.Level)
		}
		nested = nested || a.Level > 1
		expandable = expandable || a.Expandable
		if i+1 < len(items) && items[i+1].Level > a.Level && !(a.Expandable && a.Expanded) {
			report("tree item %q shows children but does not report itself expanded", a.Name)
		}
	}
	if !nested && !expandable {
		report("no tree item reports a level below 1 or that it expands")
	}
}

// a11yTreeKeys tabs in, then toggles a branch.
func a11yTreeKeys(p *a11yPage, inside bool, report func(string, ...any)) {
	on := func() (ui.AccessInfo, bool) {
		a, ok := p.focus()
		return a, ok && a.Role == ui.RoleTreeItem
	}
	for n := 0; !inside && n < 20; n++ {
		p.key(0, ui.KeyTab)
		if a, ok := p.focus(); ok && (a.Role == ui.RoleTreeItem || a.Role == ui.RoleTree) {
			break
		}
	}
	p.key(0, ui.KeyHome)
	for range 30 {
		a, ok := on()
		if ok && a.Expandable {
			break
		}
		p.key(0, ui.KeyDown)
	}
	a, ok := on()
	if !ok || !a.Expandable {
		where := p.focusKey()
		if where == "nothing" {
			where = "no element screen readers are told of"
		}
		report("Tab, Home and Down never put the focus on a tree item that expands (focus on %s)", where)
		return
	}
	first, second := ui.KeyLeft, ui.KeyRight
	if !a.Expanded {
		first, second = second, first
	}
	for _, k := range []ui.Key{first, second} {
		was, _ := on()
		p.key(0, k)
		now, ok := on()
		if !ok || now.Name != was.Name || now.Expanded == was.Expanded {
			side := map[ui.Key]string{ui.KeyLeft: "Left", ui.KeyRight: "Right"}[k]
			report("%s does not open or close the branch %q (expanded stays %v)", side, was.Name, was.Expanded)
			return
		}
	}
}
