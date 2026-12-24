package mail

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScreenShareOptions word the bar; Detail is optional.
type ScreenShareOptions struct{ Sharing, Detail, Stop string }

var (
	shareLook = s.Of(filled, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: kit.Shade(0.08)}))
	stopLook = s.Of(pill, kept, s.TextColor(s.Palette.Danger), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// ScreenShare stops the active share; cue Close.
func ScreenShare(sharing *ui.Signal[bool], o ScreenShareOptions) ui.Element {
	if sharing == nil {
		panic("mail: ScreenShare needs state")
	}
	def(&o.Sharing, "You are sharing")
	def(&o.Stop, "Stop")
	root := bar(s.Gap(10), s.Padding(8, 8, 8, 12)).Style(shareLook, s.Radius(kit.Radius(1))).Role(ui.RoleGroup)
	return slip(root, 2, sharing.Get).Children(func() {
		beat := spin(pick(sharing.Get, 1200*time.Millisecond, 0), ui.EaseInOut)
		ui.Box().BaseStyle(s.Size(8)).Style(kept, pill, s.Background(mix(s.Palette.Danger, s.Palette.AccentText, 0.2)),
			ui.LiveOpacity(func() float32 { return 0.4 + 0.6*(1-beat.Get()) }))
		glyph("monitor-up", 16)
		ui.Column().BaseStyle(s.Gap(1)).Style(rest).Children(func() {
			text(o.Sharing, 0.85, bold, line)
			if o.Detail != "" {
				text(o.Detail, 0.72, line, s.TextColor(s.Palette.AccentText.Alpha(0.8)))
			}
		})
		stop := kit.Press(ui.ButtonBase().BaseStyle(s.Padding(6, 12)).Style(stopLook).Label(o.Stop))
		stop.Disabled(func() bool { return !sharing.Get() }).OnClick(turnOff(root, sharing, sound.Close, "ScreenShare", "stopped")).Children(func() {
			bar(s.Gap(6)).Children(func() {
				glyph("square", 12)
				text(o.Stop, 0.8, bold, kept)
			})
		})
	})
}

// turnOff ends on as a user's edit of root.
func turnOff(root ui.Element, on *ui.Signal[bool], cue sound.Cue, component, event string) func() {
	return func() {
		if !on.Peek() {
			return
		}
		on.Set(false)
		root.SetChanged()
		sound.Play(cue)
		kit.Log(component, event)
	}
}
