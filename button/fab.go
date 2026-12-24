package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fabBase = s.Of(centered, s.Size(56, 56))
	fabLook = s.Of(solidLook, s.Radius(999), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: kit.Shade(0.18)}))
)

// floating returns a floating action without its click.
func floating[L ui.StringValue](label L) ui.Element {
	scale := ui.Keyframes([]ui.Keyframe{
		{Value: 0.5},
		{At: 160 * time.Millisecond, Value: 1.08, Ease: ui.EaseOut},
		{At: 240 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	return kit.Press(ui.ButtonBase().BaseStyle(fabBase).Label(label).Style(fabLook, ui.LivePose(ui.AnimatedPose{Scale: scale})))
}

// Fab bounces in with a pop cue.
func Fab[L ui.StringValue](label L, iconName string, onClick func()) ui.Element {
	needsLabel("Fab", label)
	needs("Fab", label, "onClick", onClick)
	return kit.OnClick(floating(label), sound.Pop, onClick).Children(func() { glyph(iconName) })
}
