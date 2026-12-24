package chat

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MessageAction is what a MessageMenu asks for.
type MessageAction uint8

// Message actions.
const (
	MessageNone MessageAction = iota
	MessageReply
	MessageCopy
	MessageEdit
	MessageDelete
)

// MessageMenuOptions name the four actions.
type MessageMenuOptions struct {
	Reply, Copy, Edit, Delete string
}

var (
	menuRoot = s.Of(s.MinWidth(124), s.Padding(20, 0, 0, 0))
	menuBase = s.Of(across, s.Gap(2), s.Padding(2))
	menuLook = s.Of(s.Position(s.Absolute), s.Top(0), s.InsetEnd(0), bordered, floating, s.Background(s.Palette.Background),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}}),
		s.Enter(s.Y(4), s.Opacity(0)), s.Exit(s.Y(4), s.Opacity(0)))
	toolBase = s.Of(centered, kept, s.Size(28))
)

// MessageMenu shows reply, copy, edit and delete over hovered content.
func MessageMenu(label string, action *ui.Signal[MessageAction], o MessageMenuOptions, content func()) ui.Element {
	if label == "" || action == nil || content == nil {
		panic(fmt.Sprintf("chat: MessageMenu %q needs a label, a choice and content", label))
	}
	def(&o.Reply, "Reply")
	def(&o.Copy, "Copy")
	def(&o.Edit, "Edit")
	def(&o.Delete, "Delete")
	shown := ui.NewSignal(false)
	root := ui.Box().BaseStyle(menuRoot).Style(hugged).Role(ui.RoleGroup).Label(label).OnHover(shown.Set)
	tool := func(name, glyphName string, does MessageAction, look ...s.Attr) {
		pressable(toolBase, name, hovering, rounded()).Style(look...).Tooltip(name).OnClick(func() {
			// Every click is an action, also the same one again.
			action.Set(does)
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("MessageMenu", "chosen", "action", does)
		}).Children(func() { glyph(glyphName) })
	}
	return root.Children(func() {
		content()
		ui.Show(shown, func() {
			ui.Box().BaseStyle(menuBase).Style(menuLook, rounded()).FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Children(func() {
				tool(o.Reply, "reply", MessageReply)
				tool(o.Copy, "copy", MessageCopy)
				tool(o.Edit, "pencil", MessageEdit)
				tool(o.Delete, "trash-2", MessageDelete, danger)
			})
		})
	})
}
