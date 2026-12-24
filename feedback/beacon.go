package feedback

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	beaconBase = s.Of(centered, s.Size(24, 24))
	tipBase    = s.Of(s.Margin(4, 0, 0, 0), s.MaxWidth(240), s.Padding(8, 12))
	tipLook    = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: kit.Shade(0.18)}))
)

// Beacon is a pulsing hotspot; OnChange hears clicks on it.
func Beacon(label, tip string) ui.Element {
	if label == "" || tip == "" {
		panic("feedback: Beacon needs a label and a tip")
	}
	open := ui.NewSignal(false)
	root := ui.ButtonBase().BaseStyle(beaconBase).Style(s.NoShrink(true)).Label(label)
	kit.OnClick(root, sound.Open, func() {
		open.Set(!open.Peek())
		kit.Log("Beacon", "toggled", "open", open.Peek())
		root.SetChanged()
	})
	root.Children(func() {
		const beat = 1600 * time.Millisecond
		ui.Box().Style(over, s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.4)),
			ui.LivePose(ui.AnimatedPose{Scale: pulse(0.5, 1.2, beat, ui.EaseOut)}), ui.LiveOpacity(glow(1, 0, beat, ui.EaseOut)))
		ui.Box().BaseStyle(s.Size(12, 12)).Style(s.Radius(999), s.Background(s.Palette.Accent),
			s.BorderWidth(kit.Space(0.5)), s.BorderColor(s.Palette.Background))
	})
	ui.PopoverBase(root, open, func(p ui.Element) {
		p.BaseStyle(tipBase).Style(tipLook, s.Radius(kit.Radius(1)))
		kit.Arrive(p, kit.From{Y: -4, Scale: 0.96, Fade: 1}, 0)
		ui.Text(tip)
	})
	return root
}
