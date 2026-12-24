package button

import (
	"github.com/egoist/mygo/ui"
)

// ShareButton opens share targets with an open cue.
func ShareButton[L ui.StringValue](label L, targets []Item, selected *ui.Signal[string]) ui.Element {
	needsLabel("ShareButton", label)
	choices(named("ShareButton", label), "button: ShareButton needs targets and valid selection", targets, selected)
	b := textBase("ShareButton", label).Style(surface).Children(func() {
		glyph("share-2")
		words(label)
	})
	menu(b, b, "ShareButton", targets, selected)
	return b
}
