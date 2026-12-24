package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Entry is a titled record of key and value pairs.
type Entry struct {
	ID, Title string
	Fields    []Pair
}

// DataCards lays records out as cards in a grid.
func DataCards[V ui.ListValue[Entry]](label string, entries V, chosen *ui.Signal[string]) ui.Element {
	name := who("DataCards", label)
	bad := name + " needs entries and a choice or -1"
	if label == "" || chosen == nil {
		panic(bad)
	}
	f := some(name, bad, entries, func(e Entry) string { return e.ID }, func(all []Entry) {
		unique("DataCards", label, all, func(e Entry) string { return e.Title })
	})
	one(bad, f, chosen)
	root := ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(12)).Style(filled).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		f.rows(func(e Entry) {
			b := pickCard(root, "DataCards", e.Title, f, e.ID, chosen).
				BaseStyle(s.Direction(s.Vertical), s.Align(s.Stretch), s.NoShrink(true), s.Width(224), s.Gap(8), s.Padding(12))
			b.Children(func() {
				ui.Text(e.Title).Style(bold)
				for _, p := range e.Fields {
					ui.Row().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
						kit.Muted(p.Key).Style(restLine)
						ui.Text(p.Value).Style(single)
					})
				}
			})
		})
	})
}
