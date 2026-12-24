package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var lineLook = s.Of(s.Grow(1), s.Basis(0), s.Height(1), s.Background(s.Palette.Border))

// OrSeparator puts a label between two growing lines.
func OrSeparator(label string) ui.Element {
	return ui.Box().BaseStyle(pairBase).Children(func() {
		grown := growing()
		ui.Box().Style(lineLook, s.ScaleX(grown))
		kit.Muted(label).Style(s.FontSize(kit.Rem(0.85)))
		ui.Box().Style(lineLook, s.ScaleX(grown))
	})
}
