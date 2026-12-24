package social

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BaseStyle scales with the theme's spacing; Style stays fixed.
var (
	across    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center))
	centered  = s.Of(s.Align(s.Center), s.Justify(s.Center))
	buttonRow = s.Of(across, s.Justify(s.Center), s.NoShrink(true))
	listBase  = s.Of(s.Gap(2), s.Padding(6))
	rowBase   = s.Of(across, s.Gap(10), s.Padding(8))

	filled   = s.Width(s.Fill)
	kept     = s.NoShrink(true)
	flexible = s.Of(s.Grow(1), s.MinWidth(0))
	fullLine = s.Of(filled, s.MinWidth(0), s.SingleLine(true))
	restLine = s.Of(flexible, s.SingleLine(true))
	middle   = s.TextAlign(s.Center)
	bold     = s.FontWeight(s.Bold)
	muted    = s.TextColor(s.Palette.TextMuted)
	accented = s.TextColor(s.Palette.Accent)
	round    = s.Radius(999)
	clipped  = s.Overflow(s.Clip)

	recolor  = ui.Animate(&ui.Transition{Animation: ui.Snappy})
	edge     = s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	cardLook = s.Of(filled, edge, clipped, s.Background(s.Palette.Background))
	// lit turns to the hover surface under the pointer.
	lit   = s.Of(s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
	field = s.Of(edge, s.Background(s.Palette.Background), s.FocusWithin(s.BorderColor(s.Palette.Accent)), recolor)
	solid = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))

	unfollowed = s.Of(solid, s.BorderColor(s.Palette.Accent))
	followed   = s.Of(lit, s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Border))
	floating   = s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.Palette.Text.Alpha(0.14)})
)
