package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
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
	// Every branch stays open.
	open := ui.NewSet[string]()
	all := ui.NewMemoFunc(func() []Node {
		now := read()
		check(now)
		return now
	}, nil)
	ui.WatchFunc(func() []string { return allIDs(name, all.Get(), nodeID, nodeKids) }, func(ids, _ []string) { open.Replace(ids...) }, nil)
	root := ui.Column().Style(filled)
	return root.Children(func() {
		ui.TreeBase(all, nodeID, nodeKids, func(n Node, r ui.TreeRow) {
			under := leaves(n)
			got := func() int {
				count := 0
				for _, id := range under {
					if checked.Has(id) {
						count++
					}
				}
				return count
			}
			on := func() bool { return got() == len(under) }
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(5, 0, 5, 20*float32(r.Depth()))).Children(func() {
				checkbox(n.Label, on, func() bool { return got() > 0 && got() < len(under) }, func() {
					to := !ui.Untrack(on)
					for _, id := range under {
						checked.Set(id, to)
					}
					root.SetChanged()
					kit.Log("CheckTree", "checked", "leaves", len(under), "on", to)
				})
				ui.Text(n.Label)
			})
		}).Expanded(open).RowLabel(nodeLabel).Label(label).Style(filled)
	})
}
