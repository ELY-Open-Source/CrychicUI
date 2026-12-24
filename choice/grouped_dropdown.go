package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var groupHead = s.Padding(6, 10, 4, 10)

// DropdownGroup is a titled section of options.
type DropdownGroup struct {
	ID, Title string
	Options   []string
}

func groupID(g DropdownGroup) string { return g.ID }

// GroupedDropdown is a select whose options sit under section titles.
func GroupedDropdown[V ui.ListValue[DropdownGroup]](label string, groups V, selected *ui.Signal[string]) ui.Element {
	name := who("GroupedDropdown", label)
	items := entries(name, kit.List[DropdownGroup](groups), groupID, func(g DropdownGroup) string { return g.Title }, func(g DropdownGroup) {
		if len(g.Options) == 0 {
			panic("choice: " + name + " groups need options")
		}
	})
	all := listed(name, func() []string {
		var all []string
		for _, g := range items() {
			all = append(all, g.Options...)
		}
		return all
	}, func(now []string) { distinct(name, now) })
	oneOf(name+" needs a label and a valid selection", label, all, same, selected)
	return selectOne(label, selected, selected.Get, func() { items() }, func() {
		kit.Log("GroupedDropdown", "selected")
	}, func(p picks) {
		ui.For(items, groupID, func(g DropdownGroup) {
			later := func() bool { return items()[0].ID != g.ID }
			gap := kit.Space(1)
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
				kit.Muted(g.Title).BaseStyle(groupHead).Style(s.FontSize(kit.Rem(0.8)), bold, s.BorderColor(s.Palette.Border),
					s.When(later, s.BorderWidth(1, 0, 0, 0)), s.MarginTop(func() float32 { return gap() * unit(later()) }))
				for _, option := range g.Options {
					p.option(option, option)
				}
			})
		})
	})
}
