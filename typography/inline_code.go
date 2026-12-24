package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	codeBase = s.Padding(2, 4)
	codeLook = s.Of(hugged, s.Font("monospace"), s.Radius(999), s.Background(s.Palette.Surface))
)

// InlineCode is monospace text on a surface pill.
func InlineCode[V ui.StringValue](text V) ui.Element {
	need("InlineCode", "", "text", text)
	return crossFade(ui.Text(text)).BaseStyle(codeBase).Style(codeLook, s.FontSize(kit.Rem(0.85)))
}
