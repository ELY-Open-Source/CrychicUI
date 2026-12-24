package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var headingSizes = [...]float32{2, 1.5, 1.25, 1.1, 1, 0.85}

// Heading is a leveled heading fading in.
func Heading[V ui.StringValue](text V, level int) ui.Element {
	need("Heading", "", "text", text)
	if level < 1 || level > 6 {
		panic("typography: Heading level must be 1 through 6")
	}
	e := ui.Text(text).Role(ui.RoleHeading).Level(level).Style(bold, s.FontSize(kit.Rem(headingSizes[level-1])))
	return kit.Arrive(e, kit.From{Fade: 1}, 0)
}
