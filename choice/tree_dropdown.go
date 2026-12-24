package choice

import (
	"fmt"
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	branchBase = s.Of(center, s.Size(24, 24))
	leafBase   = s.Of(s.Size(24, 24), s.NoShrink(true))
)

// TreeItem is a labeled item with nested children.
type TreeItem struct {
	ID, Label string
	Children  []TreeItem
}

func treeID(it TreeItem) string    { return it.ID }
func treeLabel(it TreeItem) string { return it.Label }

// treeRow is an item shown depth levels deep.
type treeRow struct {
	TreeItem
	depth int
}

// treeRows lists items depth first, inside those that open says.
func treeRows(items []TreeItem, depth int, open func(id string) bool) []treeRow {
	var out []treeRow
	for _, it := range items {
		out = append(out, treeRow{it, depth})
		if open(it.ID) {
			out = append(out, treeRows(it.Children, depth+1, open)...)
		}
	}
	return out
}

// TreeDropdownOptions tune a TreeDropdown; defaults read "Expand %s".
type TreeDropdownOptions struct {
	// Expand and Collapse format the branch button name.
	Expand, Collapse string
}

// TreeDropdown is a select of nested items that expand.
func TreeDropdown[V ui.ListValue[TreeItem]](label string, items V, selected *ui.Signal[string], o TreeDropdownOptions) ui.Element {
	name, read := who("TreeDropdown", label), kit.List[TreeItem](items)
	if read == nil {
		panic("choice: " + name + " needs items")
	}
	all := entries(name, func() []TreeItem {
		var all []TreeItem
		for _, row := range treeRows(read(), 0, func(string) bool { return true }) {
			all = append(all, row.TreeItem)
		}
		return all
	}, treeID, treeLabel, nil)
	oneOf(name+" needs a label and a valid selection", label, all, treeID, selected)
	if o.Expand == "" {
		o.Expand = "Expand %s"
	}
	if o.Collapse == "" {
		o.Collapse = "Collapse %s"
	}
	expanded := ui.NewSignalFunc(map[string]bool{}, nil)
	rows := func() []treeRow {
		now := expanded.Get()
		return treeRows(read(), 0, func(id string) bool { return now[id] })
	}
	shown := func() string {
		if i := place(all(), treeID, selected.Get()); i >= 0 {
			return all()[i].Label
		}
		return ""
	}
	return selectOne(label, selected, shown, func() { rows() }, func() { kit.Log("TreeDropdown", "selected") }, func(p picks) {
		ui.For(rows, func(r treeRow) string { return r.ID }, func(r treeRow) {
			ui.Row().BaseStyle(line, s.PaddingStart(20*float32(r.depth))).Style(kit.Enter).Children(func() {
				if len(r.Children) == 0 {
					ui.Box().BaseStyle(leafBase)
				} else {
					branch(r.TreeItem, expanded, o)
				}
				p.option(r.ID, r.Label).Style(s.Grow(1))
			})
		})
	})
}

// branch is the button that expands and collapses it.
func branch(it TreeItem, expanded *ui.Signal[map[string]bool], o TreeDropdownOptions) {
	open := func() bool { return expanded.Get()[it.ID] }
	b := ui.ButtonBase().Label(func() string {
		if open() {
			return fmt.Sprintf(o.Collapse, it.Label)
		}
		return fmt.Sprintf(o.Expand, it.Label)
	}).Expanded(open).BaseStyle(branchBase).Style(s.Radius(kit.Radius(1)), s.TextColor(s.Palette.TextMuted))
	kit.OnClick(b, sound.Tick, func() {
		next := maps.Clone(expanded.Peek())
		next[it.ID] = !next[it.ID]
		expanded.Set(next)
		kit.Log("TreeDropdown", "expanded", "open", next[it.ID])
	})
	kit.Press(b).Children(func() {
		ui.Icon(icon.Must("chevron-right")).Style(small, snappy, s.When(open, s.Rotate(90)))
	})
}
