package social

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerifiedOptions are the verification labels.
type VerifiedOptions struct{ Tooltip string }

var verifiedGlow = s.Background(s.Palette.Accent.Alpha(0.16))

// Verified shows a check badge with tooltip.
func Verified(label string, o VerifiedOptions) ui.Element {
	if label == "" {
		panic("social: Verified needs a label")
	}
	def(&o.Tooltip, "Verified account")
	root := ui.Box().BaseStyle(centered, s.Size(24)).Label(label).Focusable().Tooltip(o.Tooltip).
		Style(kept, round, accented, recolor, s.Background(s.Palette.Accent.Alpha(0)), s.Hover(verifiedGlow), s.Focused(verifiedGlow))
	return turn(root, -45, 0.4, 1).Children(func() { glyph("badge-check", 18) })
}
