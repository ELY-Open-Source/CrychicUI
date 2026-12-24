package typography

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Title is bold text whose changes cross-fade.
func Title[V ui.StringValue](text V) ui.Element {
	need("Title", "", "text", text)
	return crossFade(ui.Text(text)).Style(bold, s.FontSize(kit.Rem(1.25)))
}
