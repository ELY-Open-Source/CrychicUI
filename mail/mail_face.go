package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// validMails checks each message and their IDs.
func validMails(component string, all []Mail) {
	for _, m := range all {
		validMail(component, m)
	}
	unique(component, column(all, mailID))
}

// mailRows lists messages as rows that select one.
func mailRows(component string, root ui.Element, list rows[Mail], selected *ui.Signal[string]) {
	stagger := kit.Stagger()
	list.each(func(id string, m func() Mail) {
		click := choose(root, selected, id, func() { kit.Log(component, "selected", "index", list.index(id)) })
		r := row(func() string { return m().Subject }, func() bool { return selected.Get() == id }, click).Role(ui.RoleListItem)
		stagger(r).Children(func() { mailFace(m) })
	})
}

// mailFace is a message's avatar, sender, subject, preview and time.
func mailFace(m func() Mail) {
	sender, unread := func() string { return m().Sender }, func() bool { return m().Unread }
	bar(s.Gap(8)).Style(filled).Children(func() {
		ui.Box().BaseStyle(s.Size(6)).Style(kept, pill, eased,
			s.Background(func() s.Color { return s.Palette.Accent.Alpha(unit(unread())) }))
		avatar(sender, 9)
		ui.Column().BaseStyle(s.Gap(2)).Style(rest).Children(func() {
			bar(s.Gap(6)).Style(filled).Children(func() {
				text(sender, 0.85, rest, cut, s.When(unread, bold))
				ui.Show(func() bool { return m().Attached }, func() { glyph("paperclip", 12).Style(muted) })
				quiet(func() string { return m().Time }, 0.7, kept, s.When(unread, bold, s.TextColor(s.Palette.Accent)))
			})
			text(func() string { return m().Subject }, 0.8, line, s.When(unread, bold))
			ui.Show(func() bool { return m().Preview != "" }, func() {
				quiet(func() string { return m().Preview }, 0.75, line)
			})
		})
	})
}
