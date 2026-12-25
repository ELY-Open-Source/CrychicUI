package mail

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	swipeBase = s.Of(across, s.Padding(0, 16))
	layer     = s.Of(s.ColumnStart(1), s.RowStart(1))
	frontLook = s.Of(layer, filled, s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorGrab))
)

// MailRow shows a message and swipes to archive; cue Swipe.
func MailRow(message func() Mail, archived *ui.Signal[bool]) ui.Element {
	if archived == nil {
		panic("mail: MailRow needs archive state")
	}
	need(message, "MailRow", "message")
	m := ui.NewMemo(func() Mail {
		v := message()
		validMail("MailRow", v)
		return v
	})
	root := ui.Box().Style(s.Columns(s.Tracks(s.Fr(1))), filled, s.Overflow(s.Clip), s.Radius(kit.Radius(1)))
	kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
	size, drag, shown := root.Size(), ui.NewSignal(ui.Point{}), ui.NewSignal(ui.Point{})
	width := func() float32 { return root.LayoutBounds().W }
	reach := func() float32 {
		if w := size.Get().Width; w > 0 {
			return min(1, max(0, shown.Get().X/(w/2)))
		}
		return 0
	}
	archive := func() {
		if archived.Peek() {
			return
		}
		archived.Set(true)
		drag.Set(ui.Point{})
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("MailRow", "archived")
	}
	return root.Children(func() {
		ui.Box().BaseStyle(swipeBase).Style(layer, filled, s.Height(s.Fill), s.TextColor(s.Palette.AccentText),
			s.Background(func() s.Color { return s.Palette.Success.Alpha(0.25 + 0.75*reach()) })).Children(func() {
			glyph("archive", 18).Style(ui.LivePose(func() s.Transform { return s.Transform{Scale: 0.8 + 0.3*reach()} }))
		})
		front := ui.Column().BaseStyle(s.Padding(10)).Style(frontLook, s.Radius(kit.Radius(1)), s.Shadow(func() s.BoxShadow {
			return s.BoxShadow{Y: 1, Blur: 2 + 6*reach(), Color: kit.Shade(0.05 + 0.06*reach())}
		})).Focusable().Label(func() string { return m.Get().Subject }).Draggable(drag, ui.DraggableOptions{
			Axis: s.Horizontal, Animation: ui.Snappy, Shown: shown,
			Snap: func(p ui.Point) ui.Point {
				if w := width(); w > 0 && p.X > w/2 {
					return ui.Point{X: w}
				}
				return ui.Point{}
			},
			OnSettle: func(at ui.Point) {
				if w := width(); w > 0 && at.X >= w {
					archive()
				}
			},
		})
		front.OnShortcut(0, ui.KeyDelete, archive).OnShortcut(0, ui.KeyBackspace, archive)
		front.Children(func() { mailFace(m.Get) })
	})
}
