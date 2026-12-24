package mail

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InboxOptions word the card; Unread formats the count.
type InboxOptions struct{ Title, Unread, Empty string }

// Inbox lists mail, unread bold; cue Select.
func Inbox[V ui.ListValue[Mail]](mails V, selected *ui.Signal[string], o InboxOptions) ui.Element {
	if selected == nil {
		panic("mail: Inbox needs selection")
	}
	need(mails, "Inbox", "mails")
	def(&o.Title, "Inbox")
	def(&o.Unread, "%d unread")
	def(&o.Empty, "No mail here")
	list := listed(kit.List[Mail](mails), mailID, func(all []Mail) { validMails("Inbox", all) })
	unread := func() (n int) {
		for _, m := range list.all.Get() {
			if m.Unread {
				n++
			}
		}
		return n
	}
	root := card()
	return root.Children(func() {
		kit.CardHead("inbox", o.Title, func() {
			ui.Show(func() bool { return unread() > 0 }, func() {
				kit.Chip(func() string { return fmt.Sprintf(o.Unread, unread()) }, s.Palette.Accent)
			})
		})
		ui.Column().BaseStyle(s.Gap(2), s.Padding(6)).Style(filled).Role(ui.RoleList).Children(func() {
			ui.Show(list.empty, func() { nothing("mail-open", o.Empty) })
			mailRows("Inbox", root, list, selected)
		})
	})
}
