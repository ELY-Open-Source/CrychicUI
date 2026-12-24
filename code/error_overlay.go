package code

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorOverlayOptions name the close button.
type ErrorOverlayOptions struct {
	Close string
}

var (
	overlayFade = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond}, Opacity: true, Pose: true})
	oneCell     = s.Of(s.RowStart(1), s.ColumnStart(1))
	overlayHead = s.Of(across, s.Gap(8), s.Padding(8, 8, 8, 12))
	overlayBody = s.Of(down, s.Gap(2), s.Padding(12))
	scrimLook   = s.Of(s.Position(s.Absolute), s.Insets(0), s.Background(s.Palette.Background.Alpha(0.7)), overlayFade, s.Exit(s.Opacity(0)))
	panelLook   = s.Of(oneCell, s.AlignSelf(s.Start), clip, s.Background(s.Palette.Background), s.BorderWidth(1),
		s.BorderColor(s.Palette.Danger.Alpha(0.5)), s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: kit.Shade(0.16)}),
		overlayFade, s.Exit(s.Y(-24), s.Opacity(0)))
)

// ErrorOverlay slides a compile error panel down over dimmed content.
func ErrorOverlay(title, detail string, open *ui.Signal[bool], o ErrorOverlayOptions, content func()) ui.Element {
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("code: ErrorOverlay %q needs a title, open and content", title))
	}
	def(&o.Close, "Close")
	// One cell holds both; the taller sets the height.
	root := ui.Box().Style(fill, clip, rounded(), s.Columns(s.Tracks(s.Fr(1))))
	return root.Children(func() {
		ui.Box().Style(oneCell, s.MinWidth(0)).Children(content)
		ui.Show(open.Get, func() {
			kit.Arrive(ui.Box().Style(scrimLook), kit.From{Fade: 1}, 0)
			panel := ui.Column().Style(panelLook, rounded(), s.Margin(8)).Role(ui.RoleDialog).Label(title)
			kit.Arrive(panel, kit.From{Y: -24, Fade: 1}, 0).Children(func() {
				ui.Row().BaseStyle(overlayHead).Style(fill, dangerWash).Children(func() {
					ui.Icon(iconXCircle).Style(square(16), s.TextColor(s.Palette.Danger))
					ui.Text(title).Style(bold, grows, single, s.TextColor(s.Palette.Danger))
					round(always(o.Close), always("x"), smallRound, func() {
						open.Set(false)
						root.SetChanged()
						sound.Play(sound.Close)
						kit.Log("ErrorOverlay", "closed")
					})
				})
				if detail == "" {
					return
				}
				ui.Column().BaseStyle(overlayBody).Style(fill).Children(func() {
					for i, line := range linesOf(detail) {
						txt := ui.Text(untab(line)).Style(mono, font(0.8))
						if i > 0 {
							txt.Style(muted)
						}
					}
				})
			})
		})
	})
}
