package devtools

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

// Node is one element in an inspected tree.
type Node struct {
	ID, Tag  string
	Props    []Attr
	Children []Node
}

// InspectorOptions word the panel; Label takes tag and ID.
type InspectorOptions struct{ Title, Label, Props, Pick, None string }

// elements is a tree by ID; ids run top down.
type elements struct {
	ids   []string
	nodes map[string]Node
	depth map[string]int
	up    map[string]string
}

// Inspector shows an element tree and props; cue Select.
func Inspector(root func() Node, selected *ui.Signal[string], o InspectorOptions) ui.Element {
	def(&o.Title, "Inspector")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Inspector %q needs a selection", o.Title))
	}
	read := orZero(root)
	now := checked(func() elements {
		v := elements{nodes: map[string]Node{}, depth: map[string]int{}, up: map[string]string{}}
		var walk func(n Node, depth int)
		walk = func(n Node, depth int) {
			if strings.TrimSpace(n.Tag) == "" {
				panic(fmt.Sprintf("devtools: Inspector %q node %q needs a tag", o.Title, n.ID))
			}
			v.ids, v.nodes[n.ID], v.depth[n.ID] = append(v.ids, n.ID), n, depth
			for _, k := range n.Children {
				v.up[k.ID] = n.ID
				walk(k, depth+1)
			}
		}
		walk(read(), 0)
		unique("Inspector", v.ids)
		return v
	})
	def(&o.Label, "%s %s")
	def(&o.Props, "Props")
	def(&o.Pick, "Pick an element to see its props")
	def(&o.None, "No props")
	box := card(ui.RoleGroup)
	pick := func(id string) {
		if _, ok := now.Peek().nodes[id]; !ok || id == selected.Peek() {
			return
		}
		selected.Set(id)
		box.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Inspector", "selected", "index", slices.Index(now.Peek().ids, id), "depth", now.Peek().depth[id])
	}
	return box.Children(func() {
		kit.CardHead("code-xml", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprint(len(now.Get().ids)) }, s.Palette.Accent)
		})
		ui.Column().BaseStyle(s.Padding(6)).Style(filled).Children(func() { elementTree(now, selected, pick, o) })
		elementProps(func(id string) (Node, bool) { n, ok := now.Get().nodes[id]; return n, ok }, selected, o)
	})
}

// elementTree is the whole tree, open at first.
func elementTree(now *ui.Memo[elements], selected *ui.Signal[string], pick func(string), o InspectorOptions) {
	open, at, arrive := ui.NewSet(now.Peek().ids...), ui.NewSignal(selected.Peek()), kit.Stagger()
	ui.WatchFunc(func() []string { return now.Get().ids }, func(ids, _ []string) { open.Replace(ids...) }, nil)
	// A selection from outside opens the branches over it.
	ui.Watch(func() string {
		if _, ok := now.Get().nodes[selected.Get()]; ok {
			return selected.Get()
		}
		return ""
	}, func(id, _ string) {
		if id == "" {
			return
		}
		at.Set(id)
		for up, ok := now.Peek().up[id]; ok; up, ok = now.Peek().up[up] {
			open.Add(up)
		}
	})
	// The pick is the selection; the cursor is apart.
	picked := ui.NewSet[string]()
	ui.WatchFunc(func() []string {
		picked.Keys()
		return []string{selected.Get()}
	}, func(ids, _ []string) { picked.Replace(ids...) }, nil)
	t := ui.TreeBase(func() []string { return now.Get().ids[:1] }, func(id string) string { return id },
		func(id string) (kids []string) {
			for _, k := range now.Get().nodes[id].Children {
				kids = append(kids, k.ID)
			}
			return kids
		}, func(id string, h ui.TreeRow) {
			last := now.Peek().nodes[id]
			n := func() Node {
				if v, ok := now.Get().nodes[id]; ok {
					last = v
				}
				return last
			}
			tint := s.Background(s.Palette.Accent.Alpha(0.1))
			row := hoverRow(across, s.Gap(6), s.Padding(4, 8, 4, 8+16*float32(h.Depth())))
			row.Style(s.When(func() bool { return selected.Get() == id }, tint, s.Hover(tint)))
			h.Element().Style(s.When(h.Focused, s.Background(s.Palette.Accent.Alpha(0.14))))
			arrive(kit.Press(row)).Label(func() string { return fmt.Sprintf(o.Label, n().Tag, id) }).OnClick(func() { pick(id) }).Children(func() {
				fold := h.Arrow().Style(s.Size(12, 12), kept)
				if h.HasChildren() {
					fold.Children(func() {
						ui.Icon(icon.Must("chevron-right")).Style(s.Size(12, 12), muted, s.When(h.Expanded, s.Rotate(90)))
					})
				}
				elementWords(n)
			})
		})
	t.Expanded(open).SelectMany(picked).Select(at).RowLabel(func(id string) string { return fmt.Sprintf(o.Label, now.Peek().nodes[id].Tag, id) })
	t.Multiselectable(false)
	t.SelectionColor(s.Palette.Accent.Alpha(0))
	t.Label(o.Title).Style(filled).OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
			return false
		}
		pick(at.Peek())
		return true
	})
}

// elementWords is a tag with its first prop.
func elementWords(n func() Node) {
	ui.Spans(func() []ui.Span {
		return []ui.Span{{Text: "<", Style: muted}, {Text: n().Tag, Style: s.Of(bold, s.TextColor(s.Palette.Accent))}, {Text: ">", Style: muted}}
	}).BaseStyle(s.MaxWidth(144)).Style(mono, rem(0.78), kept, s.SingleLine(true))
	first := func() string {
		if len(n().Props) == 0 {
			return ""
		}
		return n().Props[0].Key + "=" + n().Props[0].Value
	}
	given(first, func() { kit.Muted(first).Style(mono, rem(0.7), restLine) })
}

// elementProps lists the props of the pick.
func elementProps(find func(id string) (Node, bool), selected *ui.Signal[string], o InspectorOptions) {
	ui.Column().BaseStyle(s.Gap(4), s.Padding(10, 12)).Style(overRule).Children(func() {
		kit.Muted(o.Props).Style(rem(0.7), bold)
		ui.DynamicOn(func() string {
			if _, ok := find(selected.Get()); ok {
				return selected.Get()
			}
			return ""
		}, func(id string) {
			if id == "" {
				kit.Muted(o.Pick).Style(rem(0.75))
				return
			}
			props := func() []Attr { n, _ := find(id); return n.Props }
			panel := ui.Column().BaseStyle(s.Gap(4)).Style(filled)
			kit.Arrive(panel, kit.From{Y: 4, Fade: 1}, 0).Children(func() {
				ui.Show(func() bool { return len(props()) == 0 }, func() { kit.Muted(o.None).Style(rem(0.75)) })
				places(func() int { return len(props()) }, func(i int) {
					value := func() string { return nth(props(), i).Value }
					ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(8)).Style(filled).Children(func() {
						kit.Muted(func() string { return nth(props(), i).Key }).BaseStyle(s.Width(96)).
							Style(mono, rem(0.72), kept, s.SingleLine(true))
						ui.Text(value).Style(mono, rem(0.72), flexible, s.TextColor(func() s.Color { return valueInk(value()) }))
					})
				})
			})
		})
	})
}
