package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DotBadgeOptions tune a DotBadge.
type DotBadgeOptions struct {
	// Color is the dot color, read once; unset is Accent.
	Color s.Color
}

var cornerDot = s.Of(s.Position(s.Absolute), s.Size(8, 8), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Background))

// DotBadge pops a dot over a child's corner.
func DotBadge(o DotBadgeOptions, content func()) ui.Element {
	need(content, "DotBadge", "content")
	if !paints(o.Color) {
		o.Color = s.Palette.Accent
	}
	return ui.Box().Style(s.AlignSelf(s.Start)).Children(func() {
		content()
		out := past(0.75)
		dot := ui.Box().BaseStyle(cornerDot).Style(s.Top(out), s.Right(out), s.Background(o.Color))
		kit.Arrive(dot, kit.From{Scale: 0.5, Fade: 1}, 0)
	})
}
