package layout

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card is the shared card surface; it lifts on hover.
func Card(content func()) ui.Element {
	need("Card", "content", content)
	return kit.Lift(kit.Card().BaseStyle(s.Gap(8), s.Padding(16))).Children(content)
}
