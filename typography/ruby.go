package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ruby places a fading annotation over base text.
func Ruby[B, A ui.StringValue](base B, annotation A) ui.Element {
	need("Ruby", "", "base", base)
	need("Ruby", base, "annotation", annotation)
	return ui.Column().Style(hugged, s.Align(s.Center)).Children(func() {
		kit.Arrive(kit.Muted(annotation).Style(s.FontSize(kit.Rem(0.75))), kit.From{Fade: 1}, 0)
		ui.Text(base)
	})
}
