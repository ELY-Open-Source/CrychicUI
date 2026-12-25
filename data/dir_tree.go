package data

import (
	"fmt"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dir is a folder, its count and subfolders.
type Dir struct {
	ID, Name string
	Count    int
	Children []Dir
}

// DirTreeOptions tune a DirTree.
type DirTreeOptions struct {
	// Expand names an arrow; it takes the name.
	Expand string
}

// DirTree is a folder tree; open and chosen hold IDs.
func DirTree[V ui.ListValue[Dir]](label string, dirs V, open *ui.Set[string], chosen *ui.Signal[string], o DirTreeOptions) ui.Element {
	name := who("DirTree", label)
	read := kit.List[Dir](dirs)
	if label == "" || read == nil || open == nil || chosen == nil || len(ui.Untrack(read)) == 0 {
		panic(name + " needs folders, open folders and a choice")
	}
	def(&o.Expand, "Expand %s")
	id, kids := func(d Dir) string { return d.ID }, func(d Dir) []Dir { return orNil(d.Children) }
	var check func(ds []Dir)
	check = func(ds []Dir) {
		for _, d := range ds {
			if d.Count < 0 {
				panic(name + " counts must not be negative")
			}
		}
		named("DirTree", label, ds, func(d Dir) string { return d.Name })
		for _, d := range ds {
			check(d.Children)
		}
	}
	all := ui.NewMemoFunc(func() []Dir {
		now := read()
		check(now)
		allIDs(name, now, id, kids)
		return now
	}, nil)
	ui.Untrack(all.Get)
	root := ui.Column().Style(filled)
	return root.Children(func() {
		// Arrows move a private cursor; Enter chooses it.
		cursor := ui.NewSignal(ui.Untrack(all.Get)[0].ID)
		ui.Watch(chosen.Get, func(id, _ string) {
			if at, ok := standIn(all.Peek(), id, open.PeekHas); ok {
				cursor.Set(at)
			}
		})
		take := func(id string) {
			choose(root, chosen, id, sound.Select, func() { kit.Log("DirTree", "chose") })
		}
		picked := picks(func() []string { return []string{chosen.Get()} })
		t := ui.TreeBase(all, id, kids, func(d Dir, r ui.TreeRow) {
			on := func() bool { return chosen.Get() == d.ID }
			pick := func() {
				choose(root, chosen, d.ID, sound.Select, func() { kit.Log("DirTree", "chose", "depth", r.Depth()) })
			}
			// Assistive technology reads and presses the row alone.
			onCursor(r)
			r.Element().Checked(on).OnClick(pick)
			treeRow(r.Depth(), func() {
				treeArrow(fmt.Sprintf(o.Expand, d.Name), r)
				// Not focusable: a click leaves the focus on the tree.
				ui.Row().BaseStyle(across, s.Gap(8), s.Padding(6, 8)).Role(ui.RoleNone).Checked(on).
					Style(rest, tinting, rounded(1), s.When(on, selected)).Children(func() {
					swapping(func() string {
						if r.HasChildren() && r.Expanded() {
							return "folder-open"
						}
						return "folder"
					}).Style(s.TextColor(s.Palette.Accent))
					ui.Text(d.Name).Style(restLine)
					kit.Numeric(strconv.Itoa(d.Count)).Style(rem(0.75), muted)
				})
			})
		})
		t.Expanded(folds(root, "DirTree", open)).SelectMany(picked).Select(cursor).RowLabel(func(d Dir) string { return d.Name }).
			OnActivate(func(d Dir) { take(d.ID) }).MoveAnimation(ui.Snappy).Label(label).Style(filled)
		t.Multiselectable(false)
		// The chosen row tints itself.
		t.SelectionColor(s.Palette.Accent.Alpha(0))
		t.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeySpace || k.Mods != 0 || !t.Focused() {
				return false
			}
			id := cursor.Peek()
			if at, ok := standIn(ui.Untrack(all.Get), id, open.PeekHas); ok && at == id {
				take(id)
			}
			return true
		})
	})
}

// standIn is id's row, or the shut folder hiding it.
func standIn(ds []Dir, id string, open func(string) bool) (string, bool) {
	for _, d := range ds {
		if d.ID == id {
			return id, true
		}
		if at, ok := standIn(d.Children, id, open); ok {
			if !open(d.ID) {
				return d.ID, true
			}
			return at, true
		}
	}
	return "", false
}
