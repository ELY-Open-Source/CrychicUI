package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is a label with nested nodes.
type Node struct {
	ID, Label string
	Children  []Node
}

func nodeID(n Node) string    { return n.ID }
func nodeKids(n Node) []Node  { return orNil(n.Children) }
func nodeLabel(n Node) string { return n.Label }

// leaves lists the leaf IDs under n.
func leaves(n Node) []string {
	if len(n.Children) == 0 {
		return []string{n.ID}
	}
	var out []string
	for _, k := range n.Children {
		out = append(out, leaves(k)...)
	}
	return out
}

// CheckTree cascades checks; checked holds leaf IDs.
func CheckTree[V ui.ListValue[Node]](label string, nodes V, checked *ui.Set[string]) ui.Element {
	name := who("CheckTree", label)
	read := kit.List[Node](nodes)
	if label == "" || read == nil || checked == nil || len(ui.Untrack(read)) == 0 {
		panic(name + " needs nodes and checks")
	}
	var check func(ns []Node)
	check = func(ns []Node) {
		named("CheckTree", label, ns, nodeLabel)
		for _, n := range ns {
			check(n.Children)
		}
	}
	// A change of nodes opens every branch.
	open := ui.NewSet[string]()
	all := ui.NewMemoFunc(func() []Node {
		now := read()
		check(now)
		return now
	}, nil)
	ui.WatchFunc(func() []string { return allIDs(name, all.Get(), nodeID, nodeKids) }, func(ids, _ []string) { open.Replace(ids...) }, nil)
	root := ui.Column().Style(filled)
	ticked := func(under []string) int {
		count := 0
		for _, id := range under {
			if checked.Has(id) {
				count++
			}
		}
		return count
	}
	flip := func(n Node) {
		under := leaves(n)
		to := ui.Untrack(func() int { return ticked(under) }) != len(under)
		for _, id := range under {
			checked.Set(id, to)
		}
		root.SetChanged()
		kit.Log("CheckTree", "checked", "leaves", len(under), "on", to)
	}
	// tick flips a row for its row or keys.
	tick := func(n Node) {
		sound.Play(sound.Toggle)
		flip(n)
	}
	return root.Children(func() {
		cursor := ui.NewSignal(ui.Untrack(all.Get)[0].ID)
		// New nodes may drop the cursor's row.
		ui.WatchFunc(all.Get, func(now, _ []Node) {
			if _, ok := find(now, cursor.Peek()); !ok && len(now) > 0 {
				cursor.Set(now[0].ID)
			}
		}, nil)
		full := picks(func() []string {
			var out []string
			var walk func(ns []Node)
			walk = func(ns []Node) {
				for _, n := range ns {
					if under := leaves(n); ticked(under) == len(under) {
						out = append(out, n.ID)
					}
					walk(n.Children)
				}
			}
			walk(all.Get())
			return out
		})
		t := ui.TreeBase(all, nodeID, nodeKids, func(n Node, r ui.TreeRow) {
			under := leaves(n)
			on := func() bool { return ticked(under) == len(under) }
			mixed := func() bool { return ticked(under) > 0 && ticked(under) < len(under) }
			// A row click ticks it, as a label does.
			onCursor(r)
			r.Element().Checked(on).AccessMixed(mixed).OnClick(func() { tick(n) })
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(5, 0, 5, 20*float32(r.Depth()))).Children(func() {
				fold := r.Arrow().Style(s.Size(16, 16), kept)
				if r.HasChildren() {
					fold.Children(func() { chevron(r.Expanded) })
				}
				// A drawn box: the row takes the click and keys.
				tickBox(func() bool { return on() || mixed() }, mixed)
				ui.Text(n.Label)
			})
		})
		// Ticked rows are the selection; the cursor is apart.
		t.Expanded(open).SelectMany(full).Select(cursor).RowLabel(nodeLabel).Label(label).Style(filled)
		t.SelectionColor(s.Palette.Accent.Alpha(0))
		// Enter and Space tick the row the arrows are on.
		t.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeySpace && k.Key != ui.KeyEnter || k.Mods != 0 || !t.Focused() {
				return false
			}
			if n, ok := find(ui.Untrack(all.Get), cursor.Peek()); ok {
				tick(n)
			}
			return true
		})
	})
}

// find is the node with id, at any depth.
func find(ns []Node, id string) (Node, bool) {
	for _, n := range ns {
		if n.ID == id {
			return n, true
		}
		if k, ok := find(n.Children, id); ok {
			return k, true
		}
	}
	return Node{}, false
}
