package navigation

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var backBase = s.Of(line, s.Gap(6), s.Padding(4, 6))

// BackLink is an arrow and label; hover nudges it.
func BackLink(label string, onClick func()) ui.Element {
	if label == "" {
		panic("navigation: BackLink needs a label")
	}
	hover := ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().Label(label).BaseStyle(backBase).Style(start, accent, s.Radius(kit.Radius(1)))).OnHover(hover.Set)
	return kit.OnClick(b, sound.Tap, onClick).Children(func() {
		glyph("arrow-left").Style(nudged(func() bool { return hover.Get() || b.Focused() }, -1, ui.Bouncy))
		ui.Text(label)
	})
}
