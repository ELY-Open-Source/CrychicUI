package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// stackBase is a column that hugs its parts, 8 apart.
var stackBase = s.Of(s.AlignSelf(s.Start), s.Gap(8))

// Feature is an icon box, title and text rising in.
func Feature(iconName, title, text string) ui.Element {
	root := ui.Column().BaseStyle(stackBase).Children(func() {
		IconBox(iconName, IconBoxOptions{})
		ui.Text(title).Style(s.FontWeight(s.Bold))
		kit.Muted(text)
	})
	return kit.Arrive(root, kit.From{Y: 8, Fade: 1}, 0)
}
