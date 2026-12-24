package mail

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PriorityInboxOptions word the sections.
type PriorityInboxOptions struct{ Important, Other, Empty string }

// PriorityInbox groups important and other messages.
func PriorityInbox[I, O ui.ListValue[Mail]](important I, other O, o PriorityInboxOptions) ui.Element {
	need(important, "PriorityInbox", "important")
	need(other, "PriorityInbox", "other")
	def(&o.Important, "Important")
	def(&o.Other, "Other")
	def(&o.Empty, "Nothing here")
	first, second := kit.List[Mail](important), kit.List[Mail](other)
	check := func([]Mail) { validMails("PriorityInbox", slices.Concat(first(), second())) }
	groups := []struct {
		title, mark string
		ink         s.Color
		list        rows[Mail]
	}{
		{o.Important, "star", s.Palette.Warning, listed(first, mailID, check)},
		{o.Other, "inbox", s.Palette.TextMuted, listed(second, mailID, check)},
	}
	return card().Children(func() {
		for g, group := range groups {
			ui.Column().BaseStyle(s.Padding(6)).Style(filled, s.When(g == 0, below)).Children(func() {
				bar(s.Gap(8), s.Padding(6)).Style(filled).Children(func() {
					glyph(group.mark, 14).Style(s.TextColor(group.ink))
					text(group.title, 0.8, bold, rest, cut)
					kit.Chip(group.list.count, group.ink)
				})
				ui.Show(group.list.empty, func() { quiet(o.Empty, 0.8).BaseStyle(s.Padding(6, 10)) })
				ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
					stagger := kit.Stagger()
					group.list.each(func(_ string, m func() Mail) {
						line := ui.Column().BaseStyle(rowBase).Style(filled, s.Radius(kit.Radius(1)))
						stagger(line).Children(func() { mailFace(m) })
					})
				})
			})
		}
	})
}
