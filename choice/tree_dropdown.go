package choice

import (
	"fmt"
	"slices"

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
	expanded, cursor, open := ui.NewSet[string](), ui.NewSignal("").OwnedWrite(), ui.NewSignal(false)
	shown := func() string {
		if i := place(all(), treeID, selected.Get()); i >= 0 {
			return all()[i].Label
		}
		return ""
	}
	root := trigger(ui.ButtonBase().Role(ui.RolePopUpButton).Label(label).Value(shown), open.Get, func() {
		ui.Text(shown).Style(single)
	})
	cells := map[string]ui.Element{}
	// up says Up opened, which starts at the end.
	var pressed, up bool
	var view ui.Element
	root.OnClick(func() {
		// The press toggled already.
		if pressed {
			pressed = false
			return
		}
		open.Set(!open.Peek())
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyUp {
			return false
		}
		up = k.Key == ui.KeyUp && !open.Peek()
		open.Set(true)
		return true
	})
	// One cue per branch opened or closed.
	ui.Watch(expanded.Len, func(now, was int) {
		if now != was {
			sound.Play(sound.Tick)
			kit.Log("TreeDropdown", "expanded", "open", now > was)
		}
	})
	choose := func(id string) {
		// A followed list may have dropped the highlighted item.
		if place(all(), treeID, id) < 0 {
			return
		}
		open.Set(false)
		if selected.Peek() != id {
			selected.Set(id)
			root.SetChanged()
		}
	}
	// Press opens, release on a row chooses, as MyGo's select.
	var from ui.Point
	root.OnPointer(func(e ui.PointerEvent) {
		switch {
		case e.Kind == ui.PointerPress && e.Button == 0:
			pressed, from = true, e.Window
			open.Set(!open.Peek())
		case e.Kind == ui.PointerRelease && e.Button == 0:
			// No click follows a release outside the trigger.
			pressed = root.LayoutBounds().Contains(e.Window)
			// A row scrolled out of the tree keeps its bounds.
			if open.Peek() && moved(from, e.Window) && view.LayoutBounds().Contains(e.Window) {
				releasedOn(cells, e.Window, choose)
			}
		case e.Kind == ui.PointerCancel:
			pressed = false
		}
	})
	place := under
	place.SwallowOutside = true
	ui.PopoverBase(root, open, func(p ui.Element) {
		// A clipped tree has no width of its own.
		panel(p, root).Style(s.MinWidth(root.LayoutBounds().W))
		now := ui.Untrack(func() []treeRow { return treeRows(read(), 0, expanded.PeekHas) })
		at := slices.IndexFunc(now, func(r treeRow) bool { return r.ID == selected.Peek() })
		if at < 0 && up {
			at = len(now) - 1
		}
		up = false
		if at >= 0 {
			cursor.Set(now[at].ID)
		} else if len(now) > 0 {
			cursor.Set(now[0].ID)
		}
		// What the tree leaves: Space chooses, Tab moves on.
		p.OnKey(func(k ui.KeyEvent) bool {
			switch {
			case k.Key == ui.KeyTab:
				open.Set(false)
			case k.Key == ui.KeySpace && k.Mods == 0:
				choose(cursor.Peek())
				return true
			}
			return false
		})
		tree := ui.TreeBase(read, treeID, subItems, func(it TreeItem, r ui.TreeRow) {
			cells[it.ID] = treeLine(it, r, selected, cursor, o, choose)
		}).Expanded(expanded).Select(cursor).RowLabel(treeLabel).OnActivate(func(it TreeItem) { choose(it.ID) })
		view = tree.Element
		// LabelledBy would hide the chosen row from screen readers.
		tree.Label(label)
		// The chosen row's fill shows the focus.
		tree.Style(s.Width(s.Fill), s.MaxHeight(288), s.Overflow(s.Scroll)).FocusRing(false).AutoFocus()
		if at >= 0 {
			tree.ScrollTo(at, s.End)
		}
	}, place)
	return edited(root, sound.Select, func() { kit.Log("TreeDropdown", "selected") })
}

// subItems is nil for a leaf, which has no branch.
func subItems(it TreeItem) []TreeItem {
	if len(it.Children) == 0 {
		return nil
	}
	return it.Children
}

// moved reports a drag past MyGo's menu slop.
func moved(a, b ui.Point) bool {
	return max(a.X-b.X, b.X-a.X) >= 4 || max(a.Y-b.Y, b.Y-a.Y) >= 4
}

// releasedOn chooses the shown cell under at.
func releasedOn(cells map[string]ui.Element, at ui.Point, choose func(id string)) {
	for id, cell := range cells {
		if cell.LayoutBounds().Contains(at) {
			choose(id)
			return
		}
	}
}

// treeLine is the content of one item's row.
func treeLine(it TreeItem, r ui.TreeRow, selected, cursor *ui.Signal[string], o TreeDropdownOptions, choose func(id string)) (cell ui.Element) {
	body := ui.Row().BaseStyle(line, s.PaddingStart(20*float32(r.Depth()))).Style(s.Width(s.Fill), kit.Enter)
	body.Children(func() {
		if r.HasChildren() {
			branch(it, r, o)
		} else {
			ui.Box().BaseStyle(leafBase)
		}
		cell = entry(ui.Row(), it.Label, func() bool { return selected.Get() == it.ID })
		cell.Style(s.Grow(1), s.When(r.Selected, hot)).OnClick(func() { choose(it.ID) }).OnPointerMove(func(float32, float32) { cursor.Set(it.ID) })
	})
	return cell
}

// branch is the button that expands and collapses it.
func branch(it TreeItem, r ui.TreeRow, o TreeDropdownOptions) {
	b := ui.ButtonBase().Label(func() string {
		if r.Expanded() {
			return fmt.Sprintf(o.Collapse, it.Label)
		}
		return fmt.Sprintf(o.Expand, it.Label)
	}).Expanded(r.Expanded).BaseStyle(branchBase).Style(s.Radius(kit.Radius(1)), s.TextColor(s.Palette.TextMuted))
	// Right and Left do this from the keyboard.
	b.TabStop(false).OnClick(r.Toggle)
	kit.Press(b).Children(func() {
		ui.Icon(icon.Must("chevron-right")).Style(small, snappy, s.When(r.Expanded, s.Rotate(90)))
	})
}
