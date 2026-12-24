package mail

import (
	"fmt"
	"maps"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThreadMessage is one message in a mail thread.
type ThreadMessage struct {
	ID, Sender, Body, Time string
}

var threadLook = s.Of(filled, kept, s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))

// MailThread toggles collapsed messages; the last starts open; cue Toggle.
func MailThread[V ui.ListValue[ThreadMessage]](messages V, open *ui.Signal[map[string]bool]) ui.Element {
	const want = "mail: MailThread needs messages and state"
	read, id := kit.List[ThreadMessage](messages), func(m ThreadMessage) string { return m.ID }
	if read == nil || open == nil {
		panic(want)
	}
	list := listed(read, id, func(all []ThreadMessage) {
		if len(all) == 0 || open.Get() == nil {
			panic(want)
		}
		for _, m := range all {
			if m.Sender == "" || m.Body == "" || m.Time == "" {
				panic(fmt.Sprintf("mail: MailThread message %q needs sender, body, and time", m.ID))
			}
		}
		unique("MailThread", column(all, id))
	})
	root := card()
	return root.Children(func() {
		stagger := kit.Stagger()
		list.each(func(id string, m func() ThreadMessage) {
			sender := func() string { return m().Sender }
			expanded := ui.NewMemo(func() bool {
				shown, set := open.Get()[id]
				return shown || !set && list.last(id)
			})
			item := ui.Column().Style(filled, s.When(func() bool { return !list.last(id) }, below))
			stagger(item).Children(func() {
				header := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(10, 12)).Style(threadLook).Label(sender).Checked(expanded))
				header.OnClick(func() {
					next := maps.Clone(open.Peek())
					next[id] = !expanded.Peek()
					open.Set(next)
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("MailThread", "toggled", "index", list.index(id), "open", next[id])
				}).Children(func() {
					bar(s.Gap(10)).Style(filled).Children(func() {
						avatar(sender, 8)
						text(sender, 0.85, bold, rest, cut)
						quiet(func() string { return m().Time }, 0.72, kept)
					})
				})
				layout.Collapse(expanded, func() {
					text(func() string { return m().Body }, 0.85, filled).BaseStyle(s.Padding(0, 12, 12, 54))
				})
			})
		})
	})
}
