package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Eyebrow is an accent label sliding in.
func Eyebrow[V ui.StringValue](text V) ui.Element {
	need("Eyebrow", "", "text", text)
	return kit.Arrive(ui.Text(text).Style(accent, bold, s.FontSize(kit.Rem(0.85))), kit.From{X: -8, Fade: 1}, 0)
}
