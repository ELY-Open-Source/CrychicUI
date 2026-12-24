package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickReply is one chip of QuickReplies.
type QuickReply struct{ ID, Text string }

var (
	repliesBase = s.Of(across, s.Wrap(true), s.Gap(6))
	replyBase   = s.Of(across, kept, s.Padding(6, 12))
	replyLook   = s.Of(pill, blushing, s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
)

// QuickReplies are reply chips; the tapped one sends.
func QuickReplies[V ui.ListValue[QuickReply]](label string, replies V, sent *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("chat: QuickReplies %q needs a label, replies and a choice or -1", label)
	read, id := kit.List[QuickReply](replies), func(r QuickReply) string { return r.ID }
	if label == "" || read == nil || sent == nil {
		panic(bad)
	}
	chips := listed(read, id, fmt.Sprintf("chat: QuickReplies %q", label), func(all []QuickReply) {
		if len(all) == 0 || !offers(all, id, sent.Get()) {
			panic(bad)
		}
		for _, r := range all {
			if r.Text == "" {
				panic(fmt.Sprintf("chat: QuickReplies %q replies must not be empty", label))
			}
		}
	})
	root := ui.Box().BaseStyle(repliesBase).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	return root.Children(func() {
		arrive := staggered(rising, 40*time.Millisecond)
		chips.each(func(id string, reply func() QuickReply) {
			text := func() string { return reply().Text }
			arrive(pressable(replyBase, text, replyLook)).OnClick(func() {
				// Every click sends, also the same reply again.
				sent.Set(id)
				root.SetChanged()
				sound.Play(sound.Send)
				kit.Log("QuickReplies", "sent", "index", chips.index(id))
			}).Children(func() { ui.Text(text).Style(oneLine) })
		})
	})
}
