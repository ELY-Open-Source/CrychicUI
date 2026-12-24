package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption is small muted text with cross-fading changes.
func Caption[V ui.StringValue](text V) ui.Element {
	need("Caption", "", "text", text)
	return crossFade(kit.Muted(text)).Style(s.FontSize(kit.Rem(0.85)))
}
