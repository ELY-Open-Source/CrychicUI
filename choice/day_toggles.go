package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	dayRow  = s.Of(across, s.Gap(6), s.AlignSelf(s.Start))
	dayBase = s.Of(center, s.Size(36, 36))
	dayLook = s.Of(round, s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// DayTogglesOptions tune DayToggles.
type DayTogglesOptions struct {
	// Letters show and Names name the days, Sunday first.
	Letters, Names [7]string
}

// DayToggles is weekday letters, each toggled on or off.
func DayToggles(label string, days *ui.Signal[[7]bool], o DayTogglesOptions) ui.Element {
	if label == "" || days == nil {
		panic("choice: DayToggles needs a label and days")
	}
	if o.Letters == ([7]string{}) {
		o.Letters = [7]string{"S", "M", "T", "W", "T", "F", "S"}
	}
	if o.Names == ([7]string{}) {
		o.Names = [7]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	}
	distinct("DayToggles", o.Names[:])
	root := ui.Row().Label(label).FocusGroup(ui.Horizontal).BaseStyle(dayRow)
	return root.Children(func() {
		for i := range o.Names {
			b := toggled(ui.RoleToggleButton, func() bool { return days.Get()[i] }, func() {
				next, n := days.Peek(), 0
				next[i] = !next[i]
				for _, on := range next {
					if on {
						n++
					}
				}
				days.Set(next)
				root.SetChanged()
				kit.Log("DayToggles", "toggled", "count", n)
			}).Label(o.Names[i]).Tooltip(o.Names[i]).BaseStyle(dayBase).Style(dayLook)
			kit.Press(b).Children(func() { ui.Text(o.Letters[i]).Style(bold) })
		}
	})
}
