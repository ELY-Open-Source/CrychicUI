package button

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Destructive is a danger button with a delete cue.
func Destructive[L ui.StringValue](label L, onClick func()) ui.Element {
	c := ui.Current()
	darker := s.Dynamic(func() s.Attr {
		t := c.Theme()
		danger, text := t.Resolve(t.Danger), t.Resolve(t.Text)
		return s.Of(s.Hover(s.Background(danger.Mix(text, 0.08))), s.Pressed(s.Background(danger.Mix(text, 0.16))))
	})
	return textButton("Destructive", label, sound.Delete, onClick).
		Style(s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Danger), darker).
		Children(func() { words(label) })
}
