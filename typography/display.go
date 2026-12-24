package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Display is hero text fading up on arrival.
func Display[V ui.StringValue](text V) ui.Element {
	need("Display", "", "text", text)
	return kit.Arrive(ui.Text(text).Style(bold, s.FontSize(kit.Rem(3))), kit.From{Y: 8, Fade: 1}, 0)
}
