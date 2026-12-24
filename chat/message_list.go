package chat

import (
	"fmt"
	"slices"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MessageListOptions tune a MessageList.
type MessageListOptions struct {
	// Height of the list, read once; zero gives the default.
	Height float32
}

// place is where a message stands in list and group.
type place struct {
	index       int
	first, last bool
}

// talk is a checked list and each message's place.
type talk struct {
	list []Message
	at   map[string]place
}

var (
	listBase = s.Height(360)
	listLook = s.Of(s.Width(s.Fill), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	rowBase  = s.Of(s.Padding(2, 12), s.Gap(4))
	// A List plays Enter for new items, not scrolled ones.
	arriving = s.Of(s.Enter(s.Y(16), s.Opacity(0)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond}, Pose: true, Opacity: true}))
)

// MessageList groups bubbles by sender; new ones slide up.
func MessageList[V ui.ListValue[Message]](label string, list V, o MessageListOptions) ui.Element {
	if label == "" {
		panic("chat: MessageList needs a label")
	}
	read := kit.List[Message](list)
	if read == nil {
		panic(fmt.Sprintf("chat: MessageList %q requires non-nil list", label))
	}
	size("MessageList", o.Height)
	now := ui.NewMemoFunc(func() talk { return grouping(label, read()) }, nil)
	fresh := map[string]bool{}
	var shown, last talk
	frame := ui.OnFrame(func(ui.Frame) bool {
		news, theirs := last.appended(shown), 0
		for _, m := range news {
			if !m.Mine {
				theirs++
			}
		}
		if len(news) > 0 {
			kit.Log("MessageList", "appended", "count", len(news), "theirs", theirs)
		}
		shown = last
		return false
	})
	// Several changes before one frame count as one.
	ui.WatchFunc(now.Get, func(t, _ talk) {
		clear(fresh)
		for _, m := range t.appended(shown) {
			fresh[m.ID] = true
		}
		last = t
		frame.Start()
	}, nil)
	root := ui.Column().BaseStyle(listBase).Style(listLook, s.Radius(kit.Radius(1))).Role(ui.RoleGroup).Label(label)
	if o.Height > 0 {
		root.Style(s.Height(o.Height))
	}
	lead := kit.Space(2)
	return root.Children(func() {
		rows := ui.List(func() []Message { return now.Get().list }, messageID, func(m Message, _ ui.ListRow) {
			at := func() place { return now.Get().at[m.ID] }
			row := ui.Column().BaseStyle(rowBase).Style(s.Width(s.Fill), s.MarginTop(func() float32 {
				if at().first {
					return lead()
				}
				return 0
			}))
			if fresh[m.ID] {
				row.Style(arriving)
			}
			row.Children(func() { line(m, at) })
		}).FollowEnd().FollowAnimation(ui.Smooth)
		rows.Label(label).
			Style(s.Grow(1), s.Justify(s.End), s.PaddingBottom(kit.Space(2)), s.Radius(kit.Radius(1))).
			// The frame clips a ring outside the list.
			Focusable().FocusRingOffset(-2)
		// Scrolled back, a List glides only after another layout.
		ui.Effect(func() {
			if rows.AtEnd() {
				rows.FollowEnd()
			}
		})
	})
}

// line shows a message with its group's sender and time.
func line(m Message, at func() place) {
	if !m.Mine {
		kit.Muted(m.Sender).Style(s.FontSize(kit.Rem(0.8)), s.FontWeight(s.Bold)).Hidden(func() bool { return !at().first })
	}
	shell(m.Mine).Children(func() { ui.Text(m.Text) })
	stamp := kit.Muted(when(m.At)).Style(s.FontSize(kit.Rem(0.75))).Hidden(func() bool { return !at().last })
	if m.Mine {
		stamp.Style(s.AlignSelf(s.End))
	}
}

// grouping checks list and finds each message's place.
func grouping(label string, list []Message) talk {
	messages("MessageList", list)
	kit.Unique(list, messageID, fmt.Sprintf("chat: MessageList %q", label))
	at := make(map[string]place, len(list))
	for i, m := range list {
		at[m.ID] = place{i, i == 0 || !grouped(list[i-1], m), i == len(list)-1 || !grouped(m, list[i+1])}
	}
	return talk{list, at}
}

// appended is what t adds after a shown list.
func (t talk) appended(before talk) []Message {
	if before.at == nil {
		return nil
	}
	from := len(before.list)
	// The last common message lines both lists up.
	for i, m := range slices.Backward(t.list) {
		if old, ok := before.at[m.ID]; ok {
			from += i - old.index
			break
		}
	}
	return t.list[min(from, len(t.list)):]
}

// grouped reports b following a closely from one sender.
func grouped(a, b Message) bool {
	return a.Sender == b.Sender && a.Mine == b.Mine && !b.At.Before(a.At) && b.At.Sub(a.At) < 5*time.Minute
}
