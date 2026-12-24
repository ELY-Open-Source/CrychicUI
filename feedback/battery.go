package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Battery fills to a level; charging pulses a bolt.
func Battery[V ui.FloatValue, B ui.BoolValue](label string, level V, charging B) ui.Element {
	v := fraction("Battery", ui.Untrack(named("Battery", label)), "level", level)
	needed("Battery", label, "charging", charging)
	c, on, fill := ui.Current(), flag(charging), eases(v, ui.Smooth)
	tint := func() s.Color {
		switch {
		case on():
			return s.Palette.Accent
		case v.Get() <= 0.2:
			return s.Palette.Danger
		}
		return s.Palette.Success
	}
	root := ui.Row().Style(atStart).Role(ui.RoleMeter).Label(label).Range(0, 1, v)
	return root.Children(func() {
		ui.ZStack().Children(func() {
			body := ui.Box().BaseStyle(s.Size(32, 16)).
				Style(s.Radius(kit.Space(1)), s.BorderWidth(kit.Space(0.375)), s.BorderColor(s.Palette.TextMuted))
			body.Children(func() {
				inset, room := kit.Space(0.5), kit.Space(6.25)
				ui.Box().Style(s.Position(s.Absolute), s.Top(inset), s.Bottom(inset), s.InsetStart(inset), s.Radius(inset),
					eased, s.Background(tint), s.Width(func() float32 { return room() * fill.Get() }))
			})
			ui.Show(on, func() {
				glyph("zap").Style(s.TextColor(s.Palette.Text),
					ui.LiveOpacity(glow(0.4, 1, 1200*time.Millisecond, ui.Bounce(ui.EaseInOut))))
			})
		})
		ui.Box().BaseStyle(s.Size(3, 8)).Style(s.Background(s.Palette.TextMuted), s.Dynamic(func() s.Attr {
			r := c.Theme().Space(0.5)
			return s.Radius(0, r, r, 0)
		}))
	})
}
