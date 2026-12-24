package display

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagOptions tune a Tag.
type TagOptions struct {
	// Icon names an optional leading Lucide icon.
	Icon string
}

// Tag is a rounded label fading in.
func Tag(text string, o TagOptions) ui.Element {
	root := ui.Box().BaseStyle(tagBase, s.AlignSelf(s.Start)).Style(s.Radius(kit.Radius(1))).Children(func() {
		if o.Icon != "" {
			ui.Icon(icon.Must(o.Icon)).Style(s.Size(16, 16))
		}
		ui.Text(text).Style(s.FontSize(kit.Rem(0.85)))
	})
	return kit.Arrive(root, kit.From{Fade: 1}, 0)
}
