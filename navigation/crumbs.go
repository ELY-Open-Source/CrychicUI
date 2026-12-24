package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Crumb is a step of a path, keyed by ID.
type Crumb struct{ ID, Label string }

// CrumbsOptions tune Crumbs.
type CrumbsOptions struct {
	// Max shows at most this many crumbs; 4 when zero.
	Max int
	// More names the menu holding the hidden crumbs.
	More string
}

var (
	crumbsBase = s.Of(across, s.Gap(4))
	crumbBase  = s.Of(line, s.Padding(0, 4))
	crumbMore  = s.Of(line, s.Padding(0, 6))
)

// step is a crumb, or the menu of those hidden.
type step struct {
	Crumb
	menu bool
}

func stepKey(p step) step { return step{Crumb{ID: p.ID}, p.menu} }

// Crumbs is a path; its middle folds away.
func Crumbs[V ui.ListValue[Crumb]](label string, path V, onPick func(id string), o CrumbsOptions) ui.Element {
	if o.Max == 0 {
		o.Max = 4
	}
	bad := fmt.Sprintf("navigation: Crumbs %q needs a path, a chosen index or -1, and Max >= 3", label)
	read := kit.List[Crumb](path)
	if label == "" || read == nil || onPick == nil || o.Max < 3 {
		panic(bad)
	}
	def(&o.More, "More")
	all := func() []Crumb {
		now := read()
		if len(now) == 0 {
			panic(bad)
		}
		kit.Unique(now, func(p Crumb) string { return p.ID }, who("Crumbs", label))
		return now
	}
	hidden := func(now []Crumb) []Crumb {
		if len(now) <= o.Max {
			return nil
		}
		return now[1 : len(now)-(o.Max-2)]
	}
	pick := func(id string) {
		sound.Play(sound.Tap)
		onPick(id)
		kit.Log("Crumbs", "picked")
	}
	return ui.Row().BaseStyle(crumbsBase).Style(start).Role(ui.RoleGroup).Label(label).Children(func() {
		ui.For(func() []step {
			now := all()
			folded := len(hidden(now))
			var out []step
			for i, p := range now[:len(now)-1] {
				switch {
				case i == 0 || i > folded:
					out = append(out, step{p, false})
				case i == 1:
					out = append(out, step{menu: true})
				}
			}
			return out
		}, stepKey, func(p step) {
			ui.Row().BaseStyle(crumbsBase).Children(func() {
				if p.menu {
					more := ui.ButtonBase().Label(o.More).Tooltip(o.More).BaseStyle(crumbMore).Style(hovers, s.Radius(kit.Radius(1)))
					kit.Press(more).Menu(func(m *ui.Menu) {
						for _, h := range hidden(ui.Untrack(all)) {
							m.Item(h.Label).OnClick(func() { pick(h.ID) })
						}
					}).Children(func() { ui.Text("…") })
				} else {
					b := ui.ButtonBase().Label(p.Label).BaseStyle(crumbBase).Style(muted, s.Hover(accent), s.Radius(kit.Radius(1)))
					kit.Press(b).OnClick(func() { pick(p.ID) }).Children(func() { ui.Text(p.Label).Style(single) })
				}
				glyph("chevron-right").Style(muted)
			})
		})
		ui.Text(func() string {
			now := all()
			return now[len(now)-1].Label
		}).Style(bold, single).ContentTransition(ui.ContentTransition{})
	})
}
