package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoSendOptions are the sent toast labels.
type UndoSendOptions struct{ Sent, Undo string }

var (
	sentLook = s.Of(filled, s.Background(s.Palette.Text), s.TextColor(s.Palette.Background),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: kit.Shade(0.18)}))
	undoLook = s.Of(kept, s.Background(s.Palette.Background.Alpha(0)), s.Hover(s.Background(s.Palette.Background.Alpha(0.12))))
)

// UndoSend undoes a sent message; cue Close.
func UndoSend(visible *ui.Signal[bool], o UndoSendOptions) ui.Element {
	if visible == nil {
		panic("mail: UndoSend needs state")
	}
	def(&o.Sent, "Message sent")
	def(&o.Undo, "Undo")
	root := bar(s.Gap(10), s.Padding(8, 8, 8, 12)).Style(sentLook, s.Radius(kit.Radius(1))).Role(ui.RoleStatus)
	return slip(root, 3, visible.Get).Children(func() {
		glyph("circle-check", 16).Style(s.TextColor(mix(s.Palette.Success, s.Palette.Background, 0.25)))
		text(o.Sent, 0.85, rest, cut)
		undo := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(6, 10)).Style(undoLook, s.Radius(kit.Radius(1)),
			s.TextColor(mix(s.Palette.Accent, s.Palette.Background, 0.35))).Label(o.Undo))
		undo.Disabled(func() bool { return !visible.Get() }).OnClick(turnOff(root, visible, sound.Close, "UndoSend", "undone")).Children(func() {
			bar(s.Gap(6)).Children(func() {
				glyph("undo-2", 14)
				text(o.Undo, 0.82, bold, kept)
			})
		})
	})
}
