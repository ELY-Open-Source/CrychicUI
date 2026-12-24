package input

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NoteInput is a borderless text area with a fading placeholder.
func NoteInput(value *ui.Signal[string], placeholder string) ui.Element {
	if value == nil {
		panic("input: NoteInput needs a value")
	}
	root := ui.Box().Style(filled, s.MinHeight(kit.Rem(10)))
	return root.Children(func() {
		in := ui.TextAreaBase(value)
		in.Label(placeholder).BaseStyle(s.Cursor(s.CursorText), s.Padding(12)).Style(filled, s.Grow(1))
		forward(root, in.Element)
		ui.Show(func() bool { return value.Get() == "" }, func() {
			kit.Muted(placeholder).PassThrough(true).
				Style(s.Position(s.Absolute), s.Left(kit.Space(3)), s.Top(kit.Space(3)), easing, s.Opacity(func() float32 {
					if in.Focused() {
						return 0.35
					}
					return 1
				}))
		})
	})
}
