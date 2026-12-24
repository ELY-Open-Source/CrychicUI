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
		ui.TreeBase(all, id, kids, func(d Dir, r ui.TreeRow) {
			on := func() bool { return chosen.Get() == d.ID }
			// Assistive technology reads the row, not the button in it.
			r.Element().Checked(on)
			treeRow(r.Depth(), func() {
				treeArrow(root, "DirTree", fmt.Sprintf(o.Expand, d.Name), r)
				ui.ButtonBase().BaseStyle(across, s.Gap(8), s.Padding(6, 8)).Label(d.Name).Checked(on).
					Style(rest, tinting, rounded(1), s.When(on, selected)).
					OnClick(func() {
						choose(root, chosen, d.ID, sound.Select, func() { kit.Log("DirTree", "chose", "depth", r.Depth()) })
					}).Children(func() {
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
		}).Expanded(open).RowLabel(func(d Dir) string { return d.Name }).MoveAnimation(ui.Snappy).Label(label).Style(filled)
	})
}
