package desktop

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrafficLightsOptions name the three buttons.
type TrafficLightsOptions struct{ Close, Minimize, Zoom string }

var lightMark = s.Of(s.TextColor(s.Palette.Text.Alpha(0.7)), eased, s.Opacity(0), s.GroupHover(s.Opacity(1)))

// TrafficLights close, minimize and zoom; cue Tap.
func TrafficLights(onClose, onMinimize, onZoom func(), o TrafficLightsOptions) ui.Element {
	def(&o.Close, "Close")
	def(&o.Minimize, "Minimize")
	def(&o.Zoom, "Zoom")
	needs("TrafficLights", "onClose", onClose)
	needs("TrafficLights", "onMinimize", onMinimize)
	needs("TrafficLights", "onZoom", onZoom)
	light := func(label, mark string, ink s.Color, press func()) {
		b := kit.Press(ui.ButtonBase().BaseStyle(middle, size(3.5, 3.5)).Label(label).Group().Style(pill, s.Background(ink),
			hoverBlend(ink, s.Palette.Text, 0.12), s.BorderWidth(1), s.BorderColor(blend(ink, s.Palette.Text, 0.2))))
		kit.OnClick(b, sound.Tap, func() {
			kit.Log("TrafficLights", "pressed", "button", label)
			press()
		}).Children(func() {
			glyph(mark, 0).Style(s.Width(kit.Space(2.5)), s.Height(kit.Space(2.5)), lightMark)
		})
	}
	root := ui.Row().BaseStyle(across, s.Gap(8)).Role(ui.RoleToolbar)
	return kit.Arrive(root, kit.From{Scale: 0.8, Fade: 1}, 0).Children(func() {
		light(o.Close, "x", s.Palette.Danger, onClose)
		light(o.Minimize, "minus", s.Palette.Warning, onMinimize)
		light(o.Zoom, "maximize-2", s.Palette.Success, onZoom)
	})
}
