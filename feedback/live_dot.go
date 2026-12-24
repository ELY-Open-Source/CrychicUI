package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveDotOptions tune a LiveDot.
type LiveDotOptions struct {
	// Text follows the dot; "LIVE" when empty.
	Text string
}

// LiveDot is a pulsing red dot beside "LIVE".
func LiveDot(o LiveDotOptions) ui.Element {
	def(&o.Text, "LIVE")
	red := s.Palette.Danger
	root := ui.Box().BaseStyle(across, s.Gap(6), s.Padding(2, 8)).Style(atStart, s.Radius(999), s.Background(red.Alpha(0.12))).
		Role(ui.RoleStatus).Label(o.Text)
	return root.Children(func() {
		const beat = 1200 * time.Millisecond
		ui.Box().BaseStyle(s.Size(8, 8)).Children(func() {
			ui.Box().Style(over, s.Radius(999), s.Background(red.Alpha(0.5)),
				ui.LivePose(ui.AnimatedPose{Scale: pulse(1, 2.2, beat, ui.EaseOut)}), ui.LiveOpacity(glow(1, 0, beat, ui.EaseOut)))
			ui.Box().Style(over, s.Radius(999), s.Background(red))
		})
		ui.Text(o.Text).Style(bold, s.FontSize(kit.Rem(0.75)), s.LetterSpacing(kit.Rem(0.04)), s.TextColor(red))
	})
}
