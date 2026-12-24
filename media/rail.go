package media

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	railBase  = s.Of(s.Height(20), s.Padding(0, 7))
	railTrack = s.Of(absolute, pill, s.InsetStart(0))
	grown     = s.Scale(1.3)
	knobLook  = s.Of(absolute, pill, snappy, s.Background(s.Palette.Accent), s.Attach(s.AnchorCenter, s.AnchorCenter),
		s.GroupHover(grown), s.GroupFocusWithin(grown))
)

// rail is a slider of pos that tells root.
func rail(root ui.Element, component, label string, pos *ui.Signal[time.Duration], total, step time.Duration, extra func()) (slider ui.Element, held *ui.Signal[bool]) {
	at := ui.NewSignal(pos.Peek().Seconds())
	ui.Watch(pos.Get, func(d, _ time.Duration) { at.Set(d.Seconds()) })
	slider = ui.SliderBase(at, 0, total.Seconds(), ui.SliderOptions{Step: step.Seconds()}).Label(label).Group().BaseStyle(railBase).Style(wide)
	slider.OnChange(func() {
		pos.Set(time.Duration(at.Peek() * float64(time.Second)))
		root.SetChanged()
	})
	held = released(slider, component, at)
	played := func() float32 { return float32(pos.Get().Seconds() / total.Seconds()) }
	slider.Children(func() {
		ui.Box().Style(fill).Children(func() {
			y := s.Top(kit.Space(2))
			ui.Box().BaseStyle(s.Height(4)).Style(railTrack, s.InsetEnd(0), y, s.Background(s.Palette.Border))
			if extra != nil {
				extra()
			}
			ui.Box().BaseStyle(s.Height(4)).Style(railTrack, y, s.Width(percent(played)), s.Background(s.Palette.Accent))
			ui.Box().Style(absolute, s.InsetStart(percent(played)), s.Top(kit.Space(2.5)), s.Size(0, 0)).Children(func() {
				ui.Box().BaseStyle(s.Size(14, 14)).Style(knobLook, s.When(held, grown))
			})
		})
	})
	return slider, held
}
