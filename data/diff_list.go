package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DiffItem is an item and how it changed.
type DiffItem struct {
	ID     string
	Change Change
	Text   string
}

// DiffListOptions tune a DiffList.
type DiffListOptions struct {
	// Added, Removed and Edited name the marks.
	Added, Removed, Edited string
}

// DiffList marks added, removed and changed items.
func DiffList[V ui.ListValue[DiffItem]](label string, items V, o DiffListOptions) ui.Element {
	name := who("DiffList", label)
	bad := name + " needs items"
	if label == "" {
		panic(bad)
	}
	f := some(name, bad, items, func(it DiffItem) string { return it.ID }, func(all []DiffItem) {
		for _, it := range all {
			if it.Change > ChangeEdited || it.Text == "" {
				panic(name + " items need text and a known change")
			}
		}
	})
	names := changeNames(o.Added, o.Removed, o.Edited)
	return frame(label).Role(ui.RoleList).Children(func() {
		f.rows(func(it DiffItem) {
			row := ui.Row().BaseStyle(rowBase, s.Padding(6, 12)).Style(filled, changeTint(it.Change)).Role(ui.RoleListItem)
			kit.Arrive(row, kit.From{X: -8, Fade: 1}, f.after(it.ID, 30*time.Millisecond)).Children(func() {
				changeMark(it.Change, names)
				text := ui.Text(it.Text).Style(rest)
				if it.Change == ChangeRemoved {
					text.Style(struck)
				}
			})
		})
	})
}
