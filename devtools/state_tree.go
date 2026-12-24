package devtools

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StateNode is one key of app state.
type StateNode struct {
	Key, Value string
	Children   []StateNode
}

// StateTreeOptions word the panel; Count takes a child count.
type StateTreeOptions struct{ Title, Count string }

// leaf is a node; nil kids make it a value.
type leaf struct {
	key, value string
	kids       []string
}

// leaves checks nodes and gives each its path.
func leaves(out map[string]leaf, n StateNode, path string) {
	if n.Key == "" {
		panic(fmt.Sprintf("devtools: StateTree node under %q needs a key", path))
	}
	unique("StateTree", column(n.Children, func(k StateNode) string { return k.Key }))
	v := leaf{key: n.Key, value: n.Value}
	for _, k := range n.Children {
		v.kids = append(v.kids, path+"/"+strconv.Quote(k.Key))
		leaves(out, k, v.kids[len(v.kids)-1])
	}
	out[path] = v
}

// StateTree shows app state; changed values flash; cue Toggle.
func StateTree(root func() StateNode, o StateTreeOptions) ui.Element {
	def(&o.Title, "State")
	def(&o.Count, "{%d}")
	read := orZero(root)
	top := func() string { return strconv.Quote(read().Key) }
	now := checked(func() map[string]leaf {
		out := map[string]leaf{}
		leaves(out, read(), top())
		return out
	})
	open, at, seen := ui.NewSet(ui.Untrack(top)), ui.NewSignal(""), map[string]string{}
	box := card(ui.RoleGroup)
	made := false
	ui.Watch(func() string {
		all := slices.Clone(open.Keys())
		slices.Sort(all)
		return strings.Join(all, "\n")
	}, func(string, string) {
		if !made {
			made = true
			return
		}
		box.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("StateTree", "toggled", "open", open.PeekLen())
	})
	toggle := func(path string) {
		if now.Peek()[path].kids != nil {
			open.Toggle(path)
		}
	}
	return box.Children(func() {
		kit.CardHead("braces", o.Title, nil)
		ui.Column().BaseStyle(s.Padding(8)).Style(filled).Children(func() {
			t := ui.TreeBase(func() []string { return []string{top()} }, func(path string) string { return path },
				func(path string) []string { return now.Get()[path].kids }, func(path string, h ui.TreeRow) {
					last := now.Peek()[path]
					v := func() leaf {
						if n, ok := now.Get()[path]; ok {
							last = n
						}
						return last
					}
					stateRow(path, v, h, seen, o).OnClick(func() { toggle(path) })
				})
			t.Expanded(open).Select(at).RowLabel(func(path string) string { return now.Peek()[path].key })
			t.Label(o.Title).Style(filled).OnKey(func(k ui.KeyEvent) bool {
				if k.Mods != 0 || k.Key != ui.KeyEnter && k.Key != ui.KeySpace {
					return false
				}
				toggle(at.Peek())
				return true
			})
		})
	})
}

// stateRow is a key with its child count or value.
func stateRow(path string, v func() leaf, h ui.TreeRow, seen map[string]string, o StateTreeOptions) ui.Element {
	row := hoverRow(across, s.Gap(6), s.Padding(4, 8, 4, 8+16*float32(h.Depth())))
	branch := func() bool { return v().kids != nil }
	flash(row, path, v, seen)
	return kit.Press(row).Label(func() string { return v().key }).Children(func() {
		chevron(h.Expanded, branch)
		ui.Text(func() string { return v().key }).BaseStyle(s.MaxWidth(144)).
			Style(mono, rem(0.78), kept, s.SingleLine(true), s.TextColor(s.Palette.Accent))
		ui.Show(branch, func() {
			kit.Muted(func() string { return fmt.Sprintf(o.Count, len(v().kids)) }).Style(mono, rem(0.72), kept)
		}, func() {
			ui.Text(func() string { return v().value }).Style(mono, rem(0.78), restLine, s.TextColor(func() s.Color { return valueInk(v().value) }))
		})
	})
}

// flash lights row as its value changes.
func flash(row ui.Element, path string, v func() leaf, seen map[string]string) {
	c, lit, stop := ui.Current(), ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	ui.WatchFunc(v, func(n, _ leaf) {
		if n.kids != nil {
			return
		}
		now := n.value
		if last, ok := seen[path]; ok && last != now {
			stop()
			lit.Set(true)
			stop = c.After(150*time.Millisecond, func() { lit.Set(false) })
		}
		seen[path] = now
	}, nil)
	glow, corner := ui.AnimateTo(func() float32 { return unit(lit.Get()) }, ui.Smooth), kit.Radius(1)
	paints(row, 0, func() { glow.Get(); corner() }, func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, s.Palette.Warning.Alpha(0.3*max(0, min(1, glow.Peek()))), ui.Untrack(corner))
	})
}

// valueInk colors a value by its look.
func valueInk(v string) s.Color {
	switch {
	case strings.HasPrefix(v, `"`):
		return s.Palette.Success
	case v == "true" || v == "false":
		return s.Palette.Warning
	case v == "null" || v == "":
		return s.Palette.TextMuted
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return s.Palette.Accent
	}
	return s.Palette.Text
}
