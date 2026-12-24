package mail

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var paneLook = s.Of(half, s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))

// ReadingPane shows selected mail beside the list.
func ReadingPane[V ui.ListValue[Mail]](mails V, selected *ui.Signal[string]) ui.Element {
	const want = "mail: ReadingPane needs messages and selection"
	read := kit.List[Mail](mails)
	if read == nil || selected == nil {
		panic(want)
	}
	list := listed(read, mailID, func(all []Mail) {
		if len(all) == 0 {
			panic(want)
		}
		validMails("ReadingPane", all)
		now := selected.Get()
		if !slices.ContainsFunc(all, func(m Mail) bool { return m.ID == now && m.Body != "" }) {
			panic(fmt.Sprintf("mail: ReadingPane selection %q needs a message with a body", now))
		}
	})
	root := card(s.Direction(s.Horizontal), s.Align(s.Stretch))
	return root.Children(func() {
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(paneLook).Role(ui.RoleList).
			Children(func() { mailRows("ReadingPane", root, list, selected) })
		ui.Column().BaseStyle(s.Padding(12)).Style(half, s.Grow(1.4)).Children(func() {
			ui.DynamicOn(selected.Get, func(id string) {
				m := list.follow(id)
				ui.Column().BaseStyle(s.Gap(10)).Style(filled, kit.Enter).Children(func() { letter(m) })
			})
		})
	})
}

// letter is a message's subject, sender, time and body.
func letter(m func() Mail) {
	sender := func() string { return m().Sender }
	text(func() string { return m().Subject }, 1, bold, filled)
	bar(s.Gap(8)).Style(filled).Children(func() {
		avatar(sender, 8)
		text(sender, 0.8, bold, rest, cut)
		quiet(func() string { return m().Time }, 0.72, kept)
	})
	text(func() string { return m().Body }, 0.82, filled, s.TextColor(mix(s.Palette.Text, s.Palette.TextMuted, 0.25)))
}
