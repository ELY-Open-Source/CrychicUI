package navigation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is a labeled destination; nil Children makes a leaf.
type Node struct {
	Label    string
	Children []Node
}

// nodes checks labels: present, slash-free, unique among siblings.
func nodes(component string, list []Node) {
	seen := map[string]bool{}
	for _, n := range list {
		if n.Label == "" || strings.Contains(n.Label, "/") || seen[n.Label] {
			panic(fmt.Sprintf("navigation: %s labels must be present, slash-free and unique among siblings: %q", component, n.Label))
		}
		seen[n.Label] = true
		nodes(component, n.Children)
	}
}

// spot is a node at its path; leaves have none.
type spot struct {
	node Node
	path string
	kids []*spot
}

// spots gives every node of list its path.
func spots(list []Node, parent string) []*spot {
	if list == nil {
		return nil
	}
	out := make([]*spot, len(list))
	for i, n := range list {
		path := n.Label
		if parent != "" {
			path = parent + "/" + n.Label
		}
		out[i] = &spot{n, path, spots(n.Children, path)}
	}
	return out
}

func findSpot(list []*spot, path string) *spot {
	for _, p := range list {
		if p.path == path {
			return p
		}
		if hit := findSpot(p.kids, path); hit != nil {
			return hit
		}
	}
	return nil
}

var (
	treeBase = s.Of(upward, s.Width(256))
	treeLook = s.Of(s.Grow(1), s.MinHeight(0), s.Gap(2))
	treeRow  = s.Of(across, s.Gap(6), s.Padding(6, 8))
	treeOn   = s.Of(tint, s.Hover(tint))
)

// tree lays nodes out as indented rows.
func tree[V ui.ListValue[Node]](component, label string, list V, chosen *ui.Signal[string], open *ui.Set[string], face func(Node, bool) string, cue sound.Cue) ui.Element {
	bad := fmt.Sprintf("navigation: %s needs a label, nodes, a choice and an open set", component)
	read := kit.List[Node](list)
	if label == "" || read == nil || chosen == nil || open == nil {
		panic(bad)
	}
	roots := ui.NewMemoFunc(func() []*spot {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		nodes(component, now)
		return spots(now, "")
	}, nil)
	root := ui.Column().BaseStyle(treeBase)
	// Its own set tells the user's moves from the app's.
	shown, at := ui.NewSet(open.PeekKeys()...), ui.NewSignal("")
	keys := func(set *ui.Set[string]) func() string {
		return func() string {
			all := slices.Clone(set.Keys())
			slices.Sort(all)
			return strings.Join(all, "\n")
		}
	}
	wanted, held := keys(open), keys(shown)
	ui.Watch(wanted, func(string, string) { shown.Replace(open.PeekKeys()...) })
	ui.Watch(held, func(now, _ string) {
		if now == ui.Untrack(wanted) {
			return
		}
		open.Replace(shown.PeekKeys()...)
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log(component, "toggled", "open", open.PeekLen())
	})
	act := func(p *spot) {
		switch {
		case p.kids != nil:
			shown.Toggle(p.path)
		case p.path != chosen.Peek():
			chosen.Set(p.path)
			root.SetChanged()
			sound.Play(cue)
			kit.Log(component, "chose", "depth", strings.Count(p.path, "/"))
		}
	}
	c, r := ui.Current(), kit.Radius(1)
	quarter := func(open func() bool) func() float32 {
		return func() float32 {
			if c.Direction() == ui.RightToLeft {
				return -90 * unit(open())
			}
			return 90 * unit(open())
		}
	}
	return root.Children(func() {
		t := ui.TreeBase(roots, func(p *spot) string { return p.path }, func(p *spot) []*spot { return p.kids }, func(p *spot, h ui.TreeRow) {
			on := func() bool { return chosen.Get() == p.path }
			box := ui.Row().BaseStyle(treeRow, s.PaddingStart(8+16*float32(h.Depth()))).
				Style(fill, hovers, s.When(on, treeOn), s.Radius(r))
			kit.Press(box).OnClick(func() { act(p) }).Children(func() {
				ui.Box().Style(small, snappy, s.Rotate(quarter(h.Expanded))).Children(func() {
					if h.HasChildren() {
						glyph("chevron-right").Style(muted)
					}
				})
				if face != nil {
					ui.Icon(func() *ui.SVG { return icon.Must(face(p.node, h.Expanded())) }).Style(small).ContentTransition(ui.ContentTransition{})
				}
				ui.Text(p.node.Label).Style(single)
			})
		}).Expanded(shown).Select(at).RowLabel(func(p *spot) string { return p.node.Label }).RowStyle(kit.Enter)
		t.Label(label).Style(treeLook).OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
				return false
			}
			if p := findSpot(roots.Peek(), at.Peek()); p != nil {
				act(p)
			}
			return true
		})
	})
}
