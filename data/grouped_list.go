package data

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Group is a titled group of items.
type Group struct {
	ID, Title string
	Items     []Item
}

// GroupedListOptions tune a GroupedList.
type GroupedListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// groupRow is a group's title, or one of its items.
type groupRow struct {
	head bool
	Item
}

type groupKey struct {
	head bool
	id   string
}

// GroupedList pins group titles; chosen is an item's ID.
func GroupedList[V ui.ListValue[Group]](label string, groups V, chosen *ui.Signal[string], o GroupedListOptions) ui.Element {
	name := who("GroupedList", label)
	bad := name + " needs groups and a choice"
	if label == "" || chosen == nil {
		panic(bad)
	}
	gs := some(name, bad, groups, func(g Group) string { return g.ID }, func(all []Group) {
		titles := map[string]bool{}
		for _, g := range all {
			if g.Title == "" || titles[g.Title] {
				panic(name + " groups need unique titles")
			}
			titles[g.Title] = true
			for _, it := range g.Items {
				if it.Text == "" {
					panic(name + " items need text")
				}
			}
			withIDs(name, g.Items, itemID)
		}
	})
	f := follow(name, bad, func() []groupRow {
		var flat []groupRow
		for _, g := range gs.all() {
			flat = append(flat, groupRow{true, Item{g.ID, g.Title}})
			for _, it := range g.Items {
				flat = append(flat, groupRow{false, it})
			}
		}
		return flat
	}, func(r groupRow) groupKey { return groupKey{r.head, r.ID} }, nil)
	check := func() {
		id := chosen.Get()
		if _, ok := f.places()[groupKey{false, id}]; !ok && id != "" {
			panic(fmt.Sprintf("%s choice %v is not an item", name, id))
		}
	}
	ui.Untrack(func() bool { check(); return true })
	ui.Effect(check)
	// Keys tell titles from items; chosen holds bare IDs.
	at := mirror(func() groupKey { return groupKey{false, chosen.Get()} })
	root := ui.Column().Style(filled, tall(o.Height))
	return root.Children(func() {
		ui.List(f.all, f.key, func(r groupRow, _ ui.ListRow) {
			if r.head {
				ui.Row().BaseStyle(across, s.Padding(6, 12)).Style(filled, s.Background(s.Palette.Surface)).Children(func() {
					kit.Muted(r.Text).Style(bold, rem(0.75))
				})
				return
			}
			ui.Row().BaseStyle(across, s.Padding(8, 12)).Style(filled).Children(func() { ui.Text(r.Text).Style(single) })
		}).Header(func(r groupRow) bool { return r.head }).RowStyle(roundRow()).Label(label).Style(filled, s.Grow(1)).
			Select(at).OnChange(func() {
			choose(root, chosen, at.Peek().id, sound.Select, func() {
				kit.Log("GroupedList", "chose", "row", f.index(at.Peek()))
			})
		})
	})
}
