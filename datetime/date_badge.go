package datetime

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	badgeSize = s.Size(56, 64)
	badgeHead = s.Of(middle, s.Padding(2))
	badgeLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: kit.Shade(0.12)}), s.Overflow(s.Clip), s.Origin(0.5, 0))
)

// DateBadge shows month over day on a leaf that flips.
func DateBadge(day func() time.Time) ui.Element {
	const bad = "datetime: DateBadge needs a day"
	if day == nil {
		panic(bad)
	}
	date := ui.NewMemo(func() time.Time {
		d := day()
		if d.IsZero() {
			panic(bad)
		}
		return midnight(d)
	})
	where := regional()
	root := ui.Box().BaseStyle(badgeSize).Style(rigid).Role(ui.RoleText).
		Label(func() string { return where().write(date.Get(), "yMMMd") })
	return root.Children(func() {
		ui.DynamicOn(date.Get, func(d time.Time) {
			turn := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 320 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			ui.Column().BaseStyle(badgeSize).Style(badgeLook, s.Radius(kit.Radius(1)), ui.LivePose(func() s.Transform {
				return s.Transform{RotateX: -90 * (1 - turn.Get()), Perspective: 400}
			})).Children(func() {
				ui.Box().BaseStyle(badgeHead).Style(wide, chosen).Children(func() {
					ui.Text(func() string { return i18n.Months(where().locale, i18n.Abbreviated, true)[d.Month()-1] }).
						Style(bold, s.FontSize(kit.Rem(0.75)))
				})
				ui.Box().BaseStyle(middle).Style(wide, s.Grow(1)).Children(func() {
					kit.Numeric(func() string { return where().write(d, "d") }).Style(bold, s.FontSize(kit.Rem(1.75)))
				})
			})
		})
	})
}
