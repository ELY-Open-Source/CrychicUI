package display

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var localeBase = s.Of(s.Padding(2, 8), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))

func filledText(v string) bool { return v != "" }

// Locale is a language pill cross-fading on change.
func Locale[V ui.StringValue](label V) ui.Element {
	shown := checked(text(label, "Locale", "label"), filledText, "display: Locale needs a label")
	return ui.Text(shown).BaseStyle(localeBase).ContentTransition(ui.ContentTransition{})
}
