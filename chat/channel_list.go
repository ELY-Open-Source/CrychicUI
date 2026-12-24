package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Channel is one row of a ChannelList.
type Channel struct {
	ID, Name string
	Unread   int
}

var (
	rowsBase    = s.Gap(2)
	channelBase = s.Of(across, kept, s.Gap(8), s.Padding(6, 10))
	channelLook = s.Of(filled, chosen, s.Checked(accent))
	unreadLook  = s.Of(kept, pill, s.Background(s.Palette.Accent))
)

// ChannelList shows "#" channels with unread dots.
func ChannelList[V ui.ListValue[Channel]](label string, channels V, selected *ui.Signal[string]) ui.Element {
	bad := fmt.Sprintf("chat: ChannelList %q needs a label, channels and a choice or -1", label)
	read, id := kit.List[Channel](channels), func(ch Channel) string { return ch.ID }
	if label == "" || read == nil || selected == nil {
		panic(bad)
	}
	rows := listed(read, id, fmt.Sprintf("chat: ChannelList %q", label), func(all []Channel) {
		if len(all) == 0 || !offers(all, id, selected.Get()) {
			panic(bad)
		}
		for _, ch := range all {
			if ch.Name == "" || ch.Unread < 0 {
				panic(fmt.Sprintf("chat: ChannelList %q channels need a name and a count", label))
			}
		}
	})
	root := ui.Column().BaseStyle(rowsBase).Style(filled).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		arrive := staggered(kit.From{Y: 6, Fade: 1}, 30*time.Millisecond)
		rows.each(func(id string, channel func() Channel) {
			name := func() string { return channel().Name }
			arrive(pressable(channelBase, name, channelLook, rounded())).Checked(func() bool { return selected.Get() == id }).OnClick(func() {
				if selected.Peek() == id {
					return
				}
				selected.Set(id)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("ChannelList", "selected", "index", rows.index(id))
			}).Children(func() {
				glyph("hash").Style(muted)
				ui.Text(name).Style(restLine)
				ui.Show(func() bool { return channel().Unread > 0 }, func() {
					kit.Arrive(ui.Box().BaseStyle(dotBase).Style(unreadLook), kit.From{Scale: 0.5, Fade: 1}, 0)
				})
			})
		})
	})
}
