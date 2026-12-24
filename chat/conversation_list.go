package chat

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/display"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Conversation is one row of a ConversationList.
type Conversation struct {
	ID, Name, Last string
	At             time.Time
	Unread         int
	Avatar         *ui.Bitmap
}

var (
	conversationBase = s.Of(across, kept, s.Gap(12), s.Padding(8, 12))
	metaBase         = s.Of(s.Align(s.End), s.Gap(4))
	countBase        = s.Of(centered, s.Padding(0, 6), s.MinHeight(18))
	countLook        = s.Of(pill, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
)

// ConversationList shows avatar, name, last line, time and unread.
func ConversationList[V ui.ListValue[Conversation]](label string, items V, selected *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("chat: ConversationList %q needs a label, items and a choice or -1", label)
	read, id := kit.List[Conversation](items), func(k Conversation) string { return k.ID }
	if label == "" || read == nil || selected == nil {
		panic(bad)
	}
	rows := listed(read, id, fmt.Sprintf("chat: ConversationList %q", label), func(all []Conversation) {
		if len(all) == 0 || !offers(all, id, selected.Get()) {
			panic(bad)
		}
		for _, k := range all {
			if k.Name == "" || k.At.IsZero() || k.Unread < 0 {
				panic(fmt.Sprintf("chat: ConversationList %q items need a name, a time and a count", label))
			}
		}
	})
	root := ui.Column().BaseStyle(rowsBase).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		arrive := staggered(kit.From{Y: 6, Fade: 1}, 30*time.Millisecond)
		rows.each(func(id string, item func() Conversation) {
			name := func() string { return item().Name }
			arrive(pressable(conversationBase, name, filled, chosen, rounded())).Checked(func() bool { return selected.Get() == id }).OnClick(func() {
				if selected.Peek() == id {
					return
				}
				selected.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ConversationList", "selected", "index", rows.index(id))
			}).Children(func() { conversation(name, item) })
		})
	})
}

// conversation is a row's avatar, lines, time and count.
func conversation(name func() string, item func() Conversation) {
	write := hours()
	display.Avatar(name, func() *ui.Bitmap { return item().Avatar })
	ui.Column().Style(flexible).Children(func() {
		ui.Text(name).Style(bold, oneLine)
		ui.Show(func() bool { return item().Last != "" }, func() {
			note(func() string { return item().Last }, 0.85).Style(oneLine)
		})
	})
	ui.Column().BaseStyle(metaBase).Style(kept).Children(func() {
		note(func() string { return write(item().At) }, 0.75)
		ui.Show(func() bool { return item().Unread > 0 }, func() {
			kit.Arrive(ui.Box().BaseStyle(countBase).Style(countLook), kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() {
				kit.Numeric(func() string { return strconv.Itoa(item().Unread) }).Style(bold, rem(0.75))
			})
		})
	})
}
