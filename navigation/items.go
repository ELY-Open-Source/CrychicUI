package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavItem is a destination's ID, label and Lucide icon.
type NavItem struct{ ID, Label, Icon string }

func navID(it NavItem) string { return it.ID }

func navIDs(list []NavItem) []string {
	ids := make([]string, len(list))
	for i, it := range list {
		ids[i] = it.ID
	}
	return ids
}

// items checks a component's items and active ID.
func items(component, label string, list []NavItem, active *ui.Signal[string]) {
	bad := fmt.Sprintf("navigation: %s needs a label, items and an active index", component)
	if label == "" || len(list) == 0 || active == nil {
		panic(bad)
	}
	for i, it := range list {
		if it.Label == "" {
			panic(fmt.Sprintf("navigation: %s item %d needs a label", component, i))
		}
		icon.Must(it.Icon)
	}
	kit.Unique(list, navID, who(component, label))
	oneOf(bad, navIDs(list), active)
}

// choose sets at to id as the user picks it.
func choose(root ui.Element, component string, at *ui.Signal[string], id string, i int) func() {
	return func() {
		if at.Peek() == id {
			return
		}
		at.Set(id)
		root.SetChanged()
		kit.Log(component, "picked", "index", i)
	}
}

var (
	navFace = s.Of(across, s.Gap(12), s.Padding(8, 12))
	navLook = s.Of(fill, muted, clear, s.Hover(lit, s.TextColor(s.Palette.Text)), s.Checked(clear, accent))
	navBase = s.Of(line, s.Justify(s.Start))
)

// navList lays out items; the highlight slides, narrow hides labels.
func navList(root ui.Element, component string, list []NavItem, active *ui.Signal[string], narrow func() float32) {
	slide, r := slides(), kit.Radius(1)
	for i, it := range list {
		on := func() bool { return active.Get() == it.ID }
		b := kit.Press(ui.ButtonBase().Label(it.Label).Checked(on).BaseStyle(navBase).Style(navLook, s.Radius(r)))
		if narrow != nil {
			b.Tooltip(func() string {
				if narrow() > 0.5 {
					return it.Label
				}
				return ""
			})
		}
		kit.OnClick(b, sound.Select, choose(root, component, active, it.ID, i)).Children(func() {
			ui.Show(on, func() { ui.Box().Style(cover, tint, slide, s.Radius(r)) })
			ui.Row().BaseStyle(navFace).Style(fill).Children(func() {
				glyph(it.Icon)
				text := ui.Text(it.Label).Style(single)
				if narrow != nil {
					text.Style(ui.LiveOpacity(func() float32 { return min(max(1-narrow(), 0), 1) }))
				}
			})
		})
	}
}
