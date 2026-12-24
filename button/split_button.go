package button

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitButton pairs a main action with a chevron menu.
func SplitButton[L ui.StringValue](label L, targets []Item, selected *ui.Signal[string], onClick func()) ui.Element {
	needsLabel("SplitButton", label)
	choices(named("SplitButton", label), "button: SplitButton needs targets and valid selection", targets, selected)
	read := str(label)
	root := ui.Row().Style(start, s.Align(s.Stretch))
	return root.Children(func() {
		solid("SplitButton", label, onClick).Style(corners(1, 0, 0, 1))
		chevron := textBase("SplitButton", func() string { return read() + " menu" }).
			Style(s.AlignSelf(s.Stretch), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), corners(0, 1, 1, 0)).
			Children(func() { glyph("chevron-down") })
		menu(root, chevron, "SplitButton", targets, selected)
	})
}
