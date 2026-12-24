package layout

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RailItem names an icon slot and its label.
type RailItem struct{ ID, Icon, Label string }

var railSlot = s.Of(s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent)))

// Rail is an icon column; the indicator slides.
func Rail(items []RailItem, active *ui.Signal[string]) ui.Element {
	const text = "layout: Rail needs items and an active index in range"
	if len(items) == 0 || active == nil {
		panic(text)
	}
	kit.Unique(items, func(it RailItem) string { return it.ID }, "layout: Rail")
	at := ui.NewMemo(func() int {
		id := active.Get()
		i := slices.IndexFunc(items, func(it RailItem) bool { return it.ID == id })
		if i < 0 {
			panic(text)
		}
		return i
	})
	pad, step := kit.Space(2), kit.Space(11)
	root := ui.Column().BaseStyle(s.Width(56), s.Gap(4), s.Padding(8), s.Align(s.Center))
	return root.Children(func() {
		y := ui.AnimateTo(func() float32 { return pad() + float32(at.Get())*step() }, ui.Snappy)
		ui.Box().BaseStyle(s.Height(40)).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(3), s.Radius(999),
			s.Background(s.Palette.Accent), ui.LivePose(ui.AnimatedPose{Y: y}))
		for i, it := range items {
			b := ui.ButtonBase().BaseStyle(rowed, s.Justify(s.Center), s.NoShrink(true), s.Size(40, 40)).
				Style(railSlot, s.Radius(kit.Radius(1))).Label(it.Label).Checked(func() bool { return at.Get() == i })
			kit.OnClick(kit.Press(b), sound.Tap, func() {
				if at.Peek() == i {
					return
				}
				active.Set(it.ID)
				root.SetChanged()
				kit.Log("Rail", "selected", "index", i)
			}).Children(func() { ui.Icon(icon.Must(it.Icon)).Style(iconSize) })
		}
	})
}
