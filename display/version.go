package display

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var versionBase = s.Of(s.Padding(2, 8), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))

// Version is a version pill cross-fading on change.
func Version[V ui.StringValue](version V) ui.Element {
	shown := checked(text(version, "Version", "version"), filledText, "display: Version needs a version")
	return ui.Text(func() string { return "v" + strings.TrimPrefix(shown.Get(), "v") }).BaseStyle(versionBase).
		ContentTransition(ui.ContentTransition{})
}
