package code

import (
	"fmt"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	keysBody  = s.Of(down, s.Gap(12), s.Padding(8, 12, 12, 12))
	keysGroup = s.Of(down, s.Gap(2))
	keysRow   = s.Of(across, s.Gap(8), s.Padding(4, 0))
	capsBase  = s.Of(across, fixed, s.Gap(4))
	capBase   = s.Of(fixed, s.MinWidth(24), s.Padding(2, 6))
	capLook   = s.Of(mono, bold, s.TextAlign(s.Center), s.Background(s.Palette.Background), s.BorderWidth(1, 1, 2, 1),
		s.BorderColor(s.Palette.Border))
)

// Shortcut is one keyboard shortcut, keys joined by "+".
type Shortcut struct {
	Keys, Action string
}

// KeyGroup is a named group of shortcuts.
type KeyGroup struct {
	Name      string
	Shortcuts []Shortcut
}

// KeyTable lists keyboard shortcuts as key caps by group.
func KeyTable(label string, groups []KeyGroup) ui.Element {
	if label == "" || len(groups) == 0 {
		panic(fmt.Sprintf("code: KeyTable %q needs a label and groups", label))
	}
	seen := map[string]bool{}
	for _, g := range groups {
		if g.Name == "" || seen[g.Name] || len(g.Shortcuts) == 0 {
			panic(fmt.Sprintf("code: KeyTable %q needs a unique name and shortcuts in every group", label))
		}
		seen[g.Name] = true
		for _, k := range g.Shortcuts {
			if k.Keys == "" || k.Action == "" || strings.Contains("+"+k.Keys+"+", "++") {
				panic(fmt.Sprintf("code: KeyTable %q needs keys and an action in every shortcut", label))
			}
		}
	}
	root := kit.Card().Style(fill).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		kit.CardHead("keyboard", label, nil)
		ui.Column().BaseStyle(keysBody).Style(fill).Children(func() {
			for gi, g := range groups {
				col := ui.Column().BaseStyle(keysGroup).Style(fill)
				kit.Arrive(col, kit.From{Y: 8, Fade: 1}, time.Duration(gi)*60*time.Millisecond).Children(func() {
					kit.Muted(g.Name).BaseStyle(s.Padding(0, 0, 4, 0)).Style(bold, font(0.7))
					for si, k := range g.Shortcuts {
						row := ui.Row().BaseStyle(keysRow).Style(fill)
						if si < len(g.Shortcuts)-1 {
							row.Style(under)
						}
						row.Children(func() {
							ui.Text(k.Action).Style(grows, font(0.85))
							ui.Row().BaseStyle(capsBase).Children(func() {
								for _, key := range strings.Split(k.Keys, "+") {
									ui.Text(key).BaseStyle(capBase).Style(capLook, s.Radius(kit.Space(1)), font(0.75))
								}
							})
						})
					}
				})
			}
		})
	})
}
