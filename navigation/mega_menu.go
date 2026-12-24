package navigation

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkGroup is a titled group of links.
type LinkGroup struct {
	ID, Title string
	Links     []string
}

func groupID(g LinkGroup) string { return g.ID }

// groups checks link groups and what hears a pick.
func groups(component, label string, gs []LinkGroup, onPick func(group, link string)) {
	if label == "" || len(gs) == 0 || onPick == nil {
		panic(fmt.Sprintf("navigation: %s needs a label, groups and a pick", component))
	}
	for g, grp := range gs {
		if grp.Title == "" || len(grp.Links) == 0 {
			panic(fmt.Sprintf("navigation: %s group %d needs a title and links", component, g))
		}
		kit.Unique(grp.Links, same, who(component, label))
	}
	kit.Unique(gs, groupID, who(component, label))
}

// openGroup checks that opened holds a group's ID or none.
func openGroup(text string, gs []LinkGroup, opened *ui.Signal[string]) {
	if opened == nil {
		panic(text)
	}
	needs(func() bool {
		id := opened.Get()
		return id == "" || slices.ContainsFunc(gs, func(g LinkGroup) bool { return g.ID == id })
	}, text)
}

var (
	megaBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(32), s.Padding(8))
	megaCol  = s.Of(upward, s.Width(160), s.Gap(2))
	megaHead = s.Padding(4, 12)
)

// MegaMenu opens a wide panel of grouped links.
func MegaMenu(label string, gs []LinkGroup, onPick func(group, link string), open *ui.Signal[bool]) ui.Element {
	groups("MegaMenu", label, gs, onPick)
	if open == nil {
		panic(fmt.Sprintf("navigation: MegaMenu %q needs open", label))
	}
	m, size := dropdown("MegaMenu", open), kit.Rem(0.75)
	opener(m.Trigger, label, open.Get, false)
	popup(m, 0, func() {
		ui.Row().BaseStyle(megaBase).Children(func() {
			for g, grp := range gs {
				ui.Column().BaseStyle(megaCol).Children(func() {
					kit.Muted(grp.Title).BaseStyle(megaHead).Style(bold, s.FontSize(size))
					for i, l := range grp.Links {
						linkRow(m, l, func() {
							onPick(grp.ID, l)
							kit.Log("MegaMenu", "picked", "group", g, "index", i)
						})
					}
				})
			}
		})
	})
	return m.Trigger
}
