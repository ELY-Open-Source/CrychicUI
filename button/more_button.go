package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoreButton shows three dots and opens a menu.
func MoreButton[L ui.StringValue](label L, targets []Item, selected *ui.Signal[string]) ui.Element {
	const bad = "button: MoreButton needs a label, targets and selection"
	if blank(label) {
		panic(bad)
	}
	choices(named("MoreButton", label), bad, targets, selected)
	b := square(label).Style(start, surface, s.Radius(kit.Radius(1))).Children(func() { glyph("ellipsis") })
	menu(b, b, "MoreButton", targets, selected)
	return b
}
