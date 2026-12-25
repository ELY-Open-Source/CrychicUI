package layout

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// workspaceDrag is a tab dragged; layout tells workspaces apart.
type workspaceDrag struct {
	layout *ui.Signal[WorkspaceLayout]
	panel  string
}

var (
	tabStrip = s.Of(s.Width(s.Fill), s.NoShrink(true), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0))
	tabBox   = s.Of(rowed, s.Gap(4), s.Padding(4, 4, 4, 10), s.NoShrink(false), s.MinWidth(0))
	tabLook  = s.Of(s.TextColor(s.Palette.TextMuted), s.Background(s.Palette.Surface.Alpha(0)),
		s.Hover(s.Background(s.Palette.Surface)), s.Checked(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text)))
	shutBox  = s.Of(s.Align(s.Center), s.Justify(s.Center), s.Size(20, 20), s.NoShrink(true))
	shutLook = s.Of(s.Radius(4), s.Hover(s.Background(s.Palette.Border)))
)

// group is one group on screen.
type group struct {
	*workspace
	path string
	bar  ui.Element
	// mark is where a dragged tab would go, -1 nowhere.
	mark *ui.Signal[int]
	// closing skips the pick after a close.
	closing bool
}

func (g *group) ids() []string { return g.layout.Get().node(g.path).Panels }

// index is the shown tab's place, -1 when none.
func (g *group) index() int {
	n := g.layout.Get().node(g.path)
	return slices.Index(n.Panels, n.shown())
}

// group makes the tabs and body at path.
func (w *workspace) group(path string, bodies map[string]ui.Element) {
	g := &group{workspace: w, path: path, mark: ui.NewSignal(-1)}
	picked := ui.NewSignal(ui.Untrack(g.index))
	// Watching both undoes a pick the caller refused.
	ui.Watch(func() [2]int { return [2]int{g.index(), picked.Get()} },
		func(v, _ [2]int) { picked.Set(v[0]) })
	ui.Column().Style(filled, s.MinWidth(0), s.MinHeight(0)).Children(func() {
		var strip ui.Element
		strip = ui.Column().Style(tabStrip).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if i := g.mark.Peek(); i >= 0 {
				x := g.markX(i) - strip.LayoutBounds().X
				p.Fill(ui.Rect{X: r.X + x - 1, Y: r.Y + 4, W: 2, H: r.H - 8}, s.Palette.Accent, 1)
			}
		})
		strip.Children(func() { g.bar = g.list(picked) })
		ui.Effect(func() {
			g.mark.Get()
			strip.Repaint()
		})
		// The margin clears the splitters' handles.
		bodies[path] = ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Margin(3)).Draw(w.follow(bodies))
	})
}

// heirOf is the tab shown where this group's room goes.
func (g *group) heirOf() string {
	if g.path == "" {
		return ""
	}
	last := len(g.path) - 1
	other := g.layout.Peek().node(g.path[:last] + string('0'+'1'-g.path[last]))
	for other.First != nil {
		other = *other.First
	}
	return other.shown()
}

// list makes the tabs, which pick, close, drag and drop.
func (g *group) list(picked *ui.Signal[int]) ui.Element {
	parts := ui.TabsBase(picked)
	parts.OnClose(func(i int) {
		ids := ui.Untrack(g.ids)
		// By OnChange this path may name a sibling.
		g.closing = i == picked.Peek()
		if i >= len(ids) {
			return
		}
		id, heir := ids[i], ""
		inside := g.contents[id].FocusWithin()
		if len(ids) == 1 && (inside || g.tabs[id].Focused()) {
			heir = g.heirOf()
		}
		// Set first: the edit remakes the heir's tab.
		g.want = heir
		if g.edit(g.layout.Peek().Close(id)) {
			sound.Play(sound.Close)
			kit.Log("Workspace", "closed", "panels", len(g.layout.Peek().named()))
		}
		if _, open := g.layout.Peek().find(id); open {
			// Refused: no later tab takes the focus.
			g.want = ""
		} else if inside && len(ids) > 1 {
			g.tabs[g.layout.Peek().node(g.path).shown()].Focus()
		}
	})
	list := parts.List
	list.OnChange(func() {
		if g.closing {
			g.closing = false
			return
		}
		ids := ui.Untrack(g.ids)
		if i := picked.Peek(); i >= 0 && i < len(ids) && g.edit(g.layout.Peek().Activate(ids[i])) {
			sound.Play(sound.Select)
			kit.Log("Workspace", "picked", "index", i)
		}
	})
	list.Label(g.label).Style(s.Width(s.Fill), s.Gap(2), s.Padding(2))
	list.OnDropOperation(func(d workspaceDrag, _ transfer.Offer) transfer.Operation {
		if d.layout != g.layout {
			return transfer.None
		}
		return transfer.Move
	}).OnDrop(g.drop).
		OnDragMove(func(_ workspaceDrag, at ui.Point) { g.mark.Set(g.dropAt(at)) }).
		OnDragOver(func(_ workspaceDrag, over bool) {
			if !over {
				g.mark.Set(-1)
			}
		})
	return list.Children(func() {
		ui.For(g.ids, func(id string) string { return id }, func(id string) {
			g.tabs[id] = g.tab(parts, id)
		})
	})
}

func (g *group) tab(parts *ui.TabsParts, id string) ui.Element {
	title := g.titles[id]
	tab := kit.Press(parts.Tab().Label(title).BaseStyle(tabBox).Style(tabLook, s.Radius(kit.Radius(1))))
	tab.DragFrom(func() any { return workspaceDrag{g.layout, id} })
	if id == g.want {
		g.want = ""
		tab.Focus()
	}
	return tab.Children(func() {
		ui.Text(title).Style(s.SingleLine(true))
		parts.CloseButton().BaseStyle(shutBox).Style(shutLook).Children(func() {
			ui.Icon(icon.Must("x")).Style(iconSize)
		})
	})
}

// drop moves a dragged tab to where at points.
func (g *group) drop(d workspaceDrag, at ui.Point) {
	i := g.dropAt(at)
	l, _ := g.layout.Peek().place(d.panel, "", g.path, i)
	if g.edit(l) {
		sound.Play(sound.Drop)
		kit.Log("Workspace", "moved", "index", i)
	}
}

// backwards reports tabs laid out right to left.
func (g *group) backwards(ids []string) bool {
	a := g.tabs[ids[0]].LayoutBounds()
	if len(ids) > 1 {
		return g.tabs[ids[1]].LayoutBounds().X < a.X
	}
	box := g.bar.LayoutBounds()
	return a.X-box.X > box.X+box.W-a.X-a.W
}

// dropAt is the index a drop at p takes.
func (g *group) dropAt(p ui.Point) int {
	ids := ui.Untrack(g.ids)
	if len(ids) == 0 {
		return 0
	}
	back := g.backwards(ids)
	for i, id := range ids {
		r := g.tabs[id].LayoutBounds()
		if (p.X < r.X+r.W/2) != back {
			return i
		}
	}
	return len(ids)
}

// markX is the window x of index i's gap.
func (g *group) markX(i int) float32 {
	ids := ui.Untrack(g.ids)
	if len(ids) == 0 {
		return g.bar.LayoutBounds().X
	}
	back, after := g.backwards(ids), i >= len(ids)
	r := g.tabs[ids[min(i, len(ids)-1)]].LayoutBounds()
	if after != back {
		return r.X + r.W
	}
	return r.X
}
