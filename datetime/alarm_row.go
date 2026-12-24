package datetime

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlarmRowOptions tune an AlarmRow.
type AlarmRowOptions struct {
	// Days names the day toggles.
	Days choice.DayTogglesOptions
}

var alarmBase = s.Of(line, s.Gap(16), s.Padding(12, 16))

// AlarmRow shows time, days and a switch; off dims it.
func AlarmRow(label string, at func() time.Time, days *ui.Signal[[7]bool], on *ui.Signal[bool], o AlarmRowOptions) ui.Element {
	if label == "" || days == nil || on == nil {
		panic("datetime: AlarmRow needs a label, days and a switch")
	}
	if at == nil {
		panic(fmt.Sprintf("datetime: AlarmRow %q requires non-nil at", label))
	}
	where := regional()
	root := ui.Row().BaseStyle(alarmBase).
		Style(wide, s.Radius(kit.Radius(1)), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	return root.Children(func() {
		lit := ui.AnimateTo(func() float32 { return 0.45 + 0.55*unit(on.Get()) }, ui.Smooth)
		ui.Column().BaseStyle(s.Gap(8)).Style(s.Grow(1), ui.LiveOpacity(lit)).Children(func() {
			ui.Column().Children(func() {
				ui.Text(func() string { return where().write(at(), "jm") }).Style(s.FontSize(kit.Rem(1.75)), s.FontWeight(600))
				kit.Muted(label)
			})
			choice.DayToggles(label, days, o.Days).OnChange(func() {
				root.SetChanged()
				kit.Log("AlarmRow", "days")
			})
		})
		forward(ui.Switch(on, "").Label(label), root, sound.Toggle, func() { kit.Log("AlarmRow", "switched", "on", on.Peek()) })
	})
}
