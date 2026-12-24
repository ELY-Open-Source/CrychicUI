package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lead is large introductory text fading in.
func Lead[V ui.StringValue](text V) ui.Element {
	need("Lead", "", "text", text)
	return kit.Arrive(ui.Text(text).Style(s.FontSize(kit.Rem(1.25))), kit.From{Fade: 1}, 0)
}
