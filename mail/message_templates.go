package mail

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SavedReply is one reusable message template.
type SavedReply struct {
	ID, Title, Body string
}

// MessageTemplatesOptions word the card.
type MessageTemplatesOptions struct{ Title string }

var (
	badgeBase = s.Of(middle, s.Size(20))
	badgeLook = s.Of(kept, pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// MessageTemplates selects a saved reply's ID, or none; cue Select.
func MessageTemplates[V ui.ListValue[SavedReply]](replies V, selected *ui.Signal[string], o MessageTemplatesOptions) ui.Element {
	const want = "mail: MessageTemplates needs replies and a selection in range"
	read, id := kit.List[SavedReply](replies), func(r SavedReply) string { return r.ID }
	if read == nil || selected == nil {
		panic(want)
	}
	def(&o.Title, "Saved replies")
	list := listed(read, id, func(all []SavedReply) {
		ids, now := column(all, id), selected.Get()
		if len(all) == 0 || now != "" && !slices.Contains(ids, now) {
			panic(want)
		}
		for _, r := range all {
			if r.Title == "" || r.Body == "" {
				panic(fmt.Sprintf("mail: MessageTemplates reply %q needs a title and body", r.ID))
			}
		}
		unique("MessageTemplates", ids)
	})
	root := card()
	return root.Children(func() {
		kit.CardHead("reply", o.Title, func() { kit.Chip(list.count, s.Palette.TextMuted) })
		ui.Column().BaseStyle(s.Gap(6), s.Padding(8)).Style(filled).Children(func() {
			stagger := kit.Stagger()
			list.each(func(id string, reply func() SavedReply) {
				title, on := func() string { return reply().Title }, func() bool { return selected.Get() == id }
				b := row(title, on, choose(root, selected, id, func() { kit.Log("MessageTemplates", "selected", "index", list.index(id)) }))
				b.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Checked(s.BorderColor(s.Palette.Accent)))
				stagger(b).Children(func() {
					ui.Box().BaseStyle(across, s.Align(s.Start), s.Gap(10)).Style(filled).Children(func() {
						ui.Column().BaseStyle(s.Gap(3)).Style(rest).Children(func() {
							text(title, 0.85, bold, line)
							quiet(func() string { return reply().Body }, 0.75, filled)
						})
						ui.Show(on, func() {
							kit.Arrive(ui.Box().BaseStyle(badgeBase).Style(badgeLook), kit.From{Scale: 0.4, Fade: 1}, 0).
								Children(func() { glyph("check", 12) })
						})
					})
				})
			})
		})
	})
}
