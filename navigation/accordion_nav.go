package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionNav opens one group of links at once.
func AccordionNav(label string, gs []LinkGroup, onPick func(group, link string), opened *ui.Signal[string]) ui.Element {
	groups("AccordionNav", label, gs, onPick)
	openGroup(fmt.Sprintf("navigation: AccordionNav %q needs an open group or -1", label), gs, opened)
	root := ui.Column().BaseStyle(upward, s.Width(256)).Label(label)
	return root.Children(func() {
		ui.Accordion(func() {
			for g, grp := range gs {
				open := ui.NewSignal(opened.Peek() == grp.ID)
				ui.Watch(opened.Get, func(id, _ string) { open.Set(id == grp.ID) })
				ui.AccordionItem(grp.Title, open, func() {
					ui.Column().BaseStyle(bodyBase).Style(fill, kit.Enter).Children(func() {
						for i, l := range grp.Links {
							row(l, func() {
								onPick(grp.ID, l)
								kit.Log("AccordionNav", "picked", "group", g, "index", i)
							})
						}
					})
				}).OnChange(func() {
					id := ""
					if open.Peek() {
						id = grp.ID
					}
					opened.Set(id)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("AccordionNav", "toggled", "group", g, "open", open.Peek())
				})
			}
		})
	})
}
