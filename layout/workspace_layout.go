package layout

import "slices"

// WorkspacePanel is a panel the app offers.
type WorkspacePanel struct {
	ID, Title string
	Content   func()
}

// WorkspaceLayout is a split, or tabs when First is nil.
type WorkspaceLayout struct {
	Vertical      bool             `json:"vertical,omitempty"`
	Percent       float32          `json:"percent,omitempty"`
	First, Second *WorkspaceLayout `json:",omitempty"`
	Panels        []string         `json:"panels,omitempty"`
	Active        string           `json:"active,omitempty"`
}

// Equal reports whether both layouts are the same.
func (l WorkspaceLayout) Equal(o WorkspaceLayout) bool {
	if l.Vertical != o.Vertical || l.Percent != o.Percent || l.Active != o.Active || !slices.Equal(l.Panels, o.Panels) {
		return false
	}
	same := func(a, b *WorkspaceLayout) bool { return a == nil && b == nil || a != nil && b != nil && a.Equal(*b) }
	return same(l.First, o.First) && same(l.Second, o.Second)
}

// Activate shows panel in its group.
func (l WorkspaceLayout) Activate(panel string) WorkspaceLayout {
	path, ok := l.find(panel)
	if !ok {
		return l
	}
	return l.edit(path, func(n *WorkspaceLayout) { n.Active = panel })
}

// Close takes panel out; an emptied group goes.
func (l WorkspaceLayout) Close(panel string) WorkspaceLayout {
	if _, ok := l.find(panel); !ok {
		return l
	}
	out, gone := l.place(panel, "", "none", 0)
	if gone {
		return WorkspaceLayout{}
	}
	return out
}

// Move puts panel, closed or not, at index at beside's.
func (l WorkspaceLayout) Move(panel, beside string, at int) WorkspaceLayout {
	to, ok := l.find(beside)
	if !ok {
		return l
	}
	out, _ := l.place(panel, "", to, at)
	return out
}

// Split moves panel into a new group beside its old.
func (l WorkspaceLayout) Split(panel string, vertical bool) WorkspaceLayout {
	path, ok := l.find(panel)
	if !ok || len(l.node(path).Panels) < 2 {
		return l
	}
	return l.edit(path, func(n *WorkspaceLayout) {
		old, _ := n.place(panel, "", "none", 0)
		*n = WorkspaceLayout{Vertical: vertical, Percent: half, First: &old,
			Second: &WorkspaceLayout{Panels: []string{panel}, Active: panel}}
	})
}

// half is the share of a split that names none.
const half = 50

// percent is the first pane's share.
func (l WorkspaceLayout) percent() float32 {
	if l.Percent == 0 {
		return half
	}
	return l.Percent
}

// shown is the panel a group shows, "" when empty.
func (l WorkspaceLayout) shown() string {
	switch {
	case slices.Contains(l.Panels, l.Active):
		return l.Active
	case len(l.Panels) > 0:
		return l.Panels[0]
	}
	return ""
}

// named lists the panels of every group, in order.
func (l WorkspaceLayout) named() []string {
	if l.First == nil {
		return l.Panels
	}
	return append(slices.Clone(l.First.named()), l.Second.named()...)
}

// shape tells the tree apart: "g" group, else both sides.
func (l WorkspaceLayout) shape() string {
	if l.First == nil {
		return "g"
	}
	axis := "h("
	if l.Vertical {
		axis = "v("
	}
	return axis + l.First.shape() + l.Second.shape() + ")"
}

// node is at path: 0 first, 1 second.
func (l WorkspaceLayout) node(path string) WorkspaceLayout {
	for _, side := range path {
		next := l.First
		if side == '1' {
			next = l.Second
		}
		if next == nil {
			return WorkspaceLayout{}
		}
		l = *next
	}
	return l
}

// find returns the path of the group naming panel.
func (l WorkspaceLayout) find(panel string) (string, bool) {
	if l.First == nil {
		return "", slices.Contains(l.Panels, panel)
	}
	if path, ok := l.First.find(panel); ok {
		return "0" + path, true
	}
	path, ok := l.Second.find(panel)
	return "1" + path, ok
}

// edit returns a copy with the node at path changed.
func (l WorkspaceLayout) edit(path string, change func(*WorkspaceLayout)) WorkspaceLayout {
	if path == "" {
		change(&l)
		return l
	}
	side := &l.First
	if path[0] == '1' {
		side = &l.Second
	}
	child := (*side).edit(path[1:], change)
	*side = &child
	return l
}

// place puts panel in the group at to only.
func (l WorkspaceLayout) place(panel, path, to string, at int) (out WorkspaceLayout, gone bool) {
	if l.First != nil {
		first, noFirst := l.First.place(panel, path+"0", to, at)
		second, noSecond := l.Second.place(panel, path+"1", to, at)
		switch {
		case noFirst:
			return second, false
		case noSecond:
			return first, false
		}
		l.First, l.Second = &first, &second
		return l, false
	}
	i := slices.Index(l.Panels, panel)
	if path != to && i < 0 {
		return l, false
	}
	was := l.shown()
	l.Panels = slices.Clone(l.Panels)
	if i >= 0 {
		l.Panels = slices.Delete(l.Panels, i, i+1)
	}
	if path == to {
		if i >= 0 && i < at {
			at--
		}
		l.Panels = slices.Insert(l.Panels, max(0, min(at, len(l.Panels))), panel)
		l.Active = panel
		return l, false
	}
	if was == panel {
		l.Active = ""
		if len(l.Panels) > 0 {
			l.Active = l.Panels[min(i, len(l.Panels)-1)]
		}
	}
	return l, len(l.Panels) == 0
}
