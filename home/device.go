package home

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceOptions word the tile; Switch takes the name.
type DeviceOptions struct{ Room, On, Off, Switch string }

var (
	deviceBase = s.Of(s.Align(s.Stretch), s.Gap(12), s.Padding(14))
	lampBase   = s.Size(32, 18)
)

// Device is a tile that switches one device; cue Toggle.
func Device(name, mark string, on *ui.Signal[bool], o DeviceOptions) ui.Element {
	if strings.TrimSpace(name) == "" || mark == "" || on == nil {
		panic(fmt.Sprintf("home: Device %q needs a name, an icon and an on state", name))
	}
	def(&o.On, "On")
	def(&o.Off, "Off")
	def(&o.Switch, "Switch %s")
	plain, edge := always(s.Palette.Border), mix(s.Palette.Border, s.Palette.Accent, 0.5)
	b := kit.Press(ui.ButtonBase().BaseStyle(deviceBase).Label(fmt.Sprintf(o.Switch, name)).Checked(on).
		Style(s.MinWidth(0), s.Radius(kit.Radius(1.5)), s.BorderWidth(1),
			s.BorderColor(func() s.Color { return pick(on.Get, edge, plain)()() }),
			fill(s.Palette.Background, s.Palette.SurfaceHover, 0.6, on.Get, 0.07)))
	kit.Arrive(b, kit.From{Y: 8, Fade: 1}, 0)
	b.Children(func() {
		ui.Row().Style(filled, s.Align(s.Start)).Children(func() {
			tile(always(mark), always(s.Palette.Accent), 10, on.Get)
			ui.Spacer()
			knob(ui.Box().BaseStyle(lampBase).Style(kept, pill, eased,
				s.Background(pick(on.Get, s.Palette.Accent, s.Palette.SurfaceHover))), on.Get, 1.0/9)
		})
		ui.Column().BaseStyle(s.Gap(2)).Style(filled).Children(func() {
			line(name, 0.88).Style(bold, filled)
			status(6, 0.72, on.Get, o.Room, func(on bool) (string, s.Color) {
				if on {
					return o.On, s.Palette.Accent
				}
				return o.Off, s.Palette.TextMuted
			})
		})
	})
	return kit.OnClick(b, sound.Toggle, flip(b, "Device", on))
}
