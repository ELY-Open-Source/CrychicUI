package display

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	achievementBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.AlignSelf(s.Start), s.Gap(8), s.Padding(4, 8),
		s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted), recolor)
	unlockedLook = s.Of(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	shining      = []ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
)

// Achievement shows an icon, name and unlock shine.
func Achievement[U ui.BoolValue](name, iconName string, unlocked U) ui.Element {
	if name == "" {
		panic("display: Achievement needs a name")
	}
	on := ui.NewMemo(flag(unlocked, named("Achievement", name), "unlocked"))
	shine := ui.NewAnimated(1, ui.Animation{})
	shown := false
	ui.Watch(on.Get, func(now, _ bool) {
		// Unlocked from the start, it does not shine.
		if now && shown {
			shine.Jump(0)
			shine.Play(shining)
		}
		shown = true
	})
	root := ui.Box().BaseStyle(achievementBase).Style(s.When(on, unlockedLook))
	root.DrawOver(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		at := shine.Peek()
		if at == 1 {
			return
		}
		w, ink := r.W/3, p.Theme().Resolve(p.Theme().AccentText)
		x := r.X - w + (r.W+2*w)*at
		p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: ink.Alpha(0), At: 0},
			{Color: ink.Alpha(0.35), At: 0.5},
			{Color: ink.Alpha(0), At: 1},
		}}, 0)
	}))
	ui.Effect(func() {
		shine.Get()
		root.Repaint()
	})
	return root.Children(func() {
		ui.Icon(icon.Must(iconName)).Style(s.Size(16, 16))
		ui.Text(name).Style(s.FontSize(kit.Rem(0.85)))
	})
}
