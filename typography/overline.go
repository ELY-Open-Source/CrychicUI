package typography

import (
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Overline is an uppercase spaced label with cross-fading changes.
func Overline[V ui.StringValue](text V) ui.Element {
	need("Overline", "", "text", text)
	read := str(text)
	return crossFade(kit.Muted(func() string { return strings.ToUpper(read()) })).
		Style(s.FontSize(kit.Rem(0.75)), s.LetterSpacing(kit.Rem(0.08)))
}
