package layout

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// workspace is what one Workspace's parts share.
type workspace struct {
	label, name string
	panels      []WorkspacePanel
	titles      map[string]string
	layout      *ui.Signal[WorkspaceLayout]
	root        ui.Element
	// rects are the group bodies in root, by path.
	rects *ui.Signal[map[string]ui.Rect]
	// tabs are the panels' tabs; want's is focused when made.
	tabs map[string]ui.Element
	want string
	// bodies of the panels, which hold their own focus.
	contents map[string]ui.Element
}

// Workspace docks panels into split groups of draggable tabs.
func Workspace(label string, panels []WorkspacePanel, layout *ui.Signal[WorkspaceLayout]) ui.Element {
	w := &workspace{label: label, name: fmt.Sprintf("layout: Workspace %q", label), panels: panels,
		titles: map[string]string{}, layout: layout, tabs: map[string]ui.Element{},
		contents: map[string]ui.Element{},
		rects:    ui.NewSignalFunc(map[string]ui.Rect{}, maps.Equal[map[string]ui.Rect])}
	if len(panels) == 0 {
		panic(fmt.Sprintf("layout: Workspace %q requires at least one panel", label))
	}
	if layout == nil {
		panic(w.name + " requires non-nil layout")
	}
	kit.Unique(panels, func(p WorkspacePanel) string { return p.ID }, w.name)
	for _, p := range panels {
		if p.Content == nil {
			panic(w.name + " requires non-nil Content")
		}
		w.titles[p.ID] = p.Title
	}
	w.root = ui.Column().BaseStyle(s.Grow(1), s.MinWidth(0), s.MinHeight(0))
	return w.root.Children(func() {
		// Made first: it runs before any tab is remade.
		ui.WatchFunc(w.checked, w.keepFocus, WorkspaceLayout.Equal)
		ui.Column().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(w.shape, func(string) {
				bodies := map[string]ui.Element{}
				w.node("", bodies)
				w.measure(bodies)
			})
		})
		// Contents live here, so a moved panel keeps its state.
		ui.Box().PassThrough(true).Style(covered).Children(func() {
			ui.For(w.open, func(id string) string { return id }, w.content)
		})
	})
}

// check panics on a layout it cannot show.
func (w *workspace) check(l WorkspaceLayout) {
	switch {
	case l.First == nil && l.Second != nil:
		panic(w.name + " requires non-nil First")
	case l.First != nil && l.Second == nil:
		panic(w.name + " requires non-nil Second")
	}
	if !finite(l.Percent) || l.Percent < 0 {
		panic(w.name + " Percent must be finite and non-negative")
	}
	ids := l.Panels
	if l.Active != "" {
		ids = append(slices.Clone(ids), l.Active)
	}
	for _, id := range ids {
		if _, ok := w.titles[id]; !ok {
			panic(fmt.Sprintf("layout: Workspace %q unknown panel ID %q", w.label, id))
		}
	}
	if l.First != nil {
		w.check(*l.First)
		w.check(*l.Second)
	}
}

// checked is the layout, which panics if it cannot show.
func (w *workspace) checked() WorkspaceLayout {
	l := w.layout.Get()
	w.check(l)
	kit.Unique(l.named(), func(id string) string { return id }, w.name)
	return l
}

// shape tells when to remake the groups.
func (w *workspace) shape() string { return w.layout.Get().shape() }

// keepFocus notes a focused tab about to be remade.
func (w *workspace) keepFocus(now, was WorkspaceLayout) {
	for id, tab := range w.tabs {
		path, open := now.find(id)
		if !open || !tab.Focused() {
			continue
		}
		if old, _ := was.find(id); path != old || now.shape() != was.shape() {
			w.want = id
		}
	}
}

// node makes the split or group at path.
func (w *workspace) node(path string, bodies map[string]ui.Element) {
	n := w.layout.Peek().node(path)
	if n.First == nil {
		w.group(path, bodies)
		return
	}
	lay := ui.SplitPercent
	if n.Vertical {
		lay = ui.SplitVerticalPercent
	}
	share := func() float32 { return w.layout.Get().node(path).percent() }
	size := ui.NewSignal(n.percent())
	// Watching both undoes a resize the caller refused.
	ui.Watch(func() [2]float32 { return [2]float32{share(), size.Get()} },
		func(v, _ [2]float32) { size.Set(v[0]) })
	split := lay(size, func() { w.node(path+"0", bodies) }, func() { w.node(path+"1", bodies) })
	split.Style(filled).OnChange(func() {
		if v := size.Peek(); v != share() {
			w.edit(w.layout.Peek().edit(path, func(n *WorkspaceLayout) { n.Percent = v }))
			kit.Log("Workspace", "resized", "percent", v)
		}
	})
}

// edit stores a user's change and tells the caller once.
func (w *workspace) edit(l WorkspaceLayout) bool {
	if l.Equal(w.layout.Peek()) {
		return false
	}
	w.layout.Set(l)
	w.root.SetChanged()
	return true
}

// measure places the group bodies anew as any is sized.
func (w *workspace) measure(bodies map[string]ui.Element) {
	ui.Watch(func() string {
		var sizes strings.Builder
		for _, path := range slices.Sorted(maps.Keys(bodies)) {
			fmt.Fprint(&sizes, path, bodies[path].Size().Get())
		}
		return sizes.String()
	}, func(string, string) {
		w.rects.Set(w.places(bodies))
	})
}

// places are the laid-out bodies, relative to root.
func (w *workspace) places(bodies map[string]ui.Element) map[string]ui.Rect {
	next, o := map[string]ui.Rect{}, w.root.LayoutBounds()
	for path, el := range bodies {
		r := el.LayoutBounds()
		r.X, r.Y = r.X-o.X, r.Y-o.Y
		// All zero is not laid out; an emptied body counts.
		if r != (ui.Rect{}) {
			next[path] = r
		}
	}
	return next
}

// follow catches a body that moves without resizing.
func (w *workspace) follow(bodies map[string]ui.Element) func(*ui.Painter, ui.Rect) {
	c := ui.Current()
	return func(*ui.Painter, ui.Rect) {
		if !maps.Equal(w.places(bodies), w.rects.Peek()) {
			c.Post(func() { w.rects.Set(w.places(bodies)) })
		}
	}
}

// open lists the named panels' IDs, in the app's order.
func (w *workspace) open() []string {
	named := map[string]bool{}
	for _, id := range w.layout.Get().named() {
		named[id] = true
	}
	var out []string
	for _, p := range w.panels {
		if named[p.ID] {
			out = append(out, p.ID)
		}
	}
	return out
}

// content makes a panel once, laid over its group.
func (w *workspace) content(id string) {
	p := w.panels[slices.IndexFunc(w.panels, func(p WorkspacePanel) bool { return p.ID == id })]
	// last holds it in place while its group is remade.
	var last ui.Rect
	place := func() (ui.Rect, bool) {
		l := w.layout.Get()
		path, ok := l.find(p.ID)
		if r, known := w.rects.Get()[path]; ok && known {
			last = r
		}
		return last, ok && l.node(path).shown() == p.ID
	}
	w.contents[id] = ui.Column().Label(p.Title).Role(ui.RoleTabPanel).BaseStyle(s.Padding(8), s.Gap(8)).
		Hidden(func() bool {
			r, shown := place()
			return !shown || r.W == 0 || r.H == 0
		}).
		Style(s.Position(s.Absolute), s.Overflow(s.Clip), s.Dynamic(func() s.Attr {
			r, _ := place()
			return s.Of(s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H))
		})).Children(p.Content)
}
