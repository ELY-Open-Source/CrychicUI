package choice

import (
	"math"
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	below    = s.Attach(s.AnchorTop, s.AnchorTop)
	tickMark = s.Of(below, s.Width(1), s.Background(s.Palette.TextMuted.Alpha(0.6)))
	tickName = s.Of(below, s.NoWrap(true), quickly, s.TextColor(s.Palette.TextMuted))
)

// TickSliderOptions tune a TickSlider.
type TickSliderOptions struct {
	// Labels name each tick; the values when empty.
	Labels []string
}

// TickSlider is a stepped slider with tick marks and labels.
func TickSlider(label string, value *ui.Signal[float64], lo, hi, step float64, o TickSliderOptions) ui.Element {
	sliderArgs("TickSlider", label, value, lo, hi, step)
	steps := (hi - lo) / step
	n := int(math.Round(steps)) + 1
	if !(step > 0) || math.Abs(steps-math.Round(steps)) > 1e-9 || n < 2 || n > 21 {
		panic("choice: " + who("TickSlider", label) + " needs a step dividing the range into at most 20")
	}
	if len(o.Labels) == 0 {
		for i := range n {
			o.Labels = append(o.Labels, strconv.FormatFloat(lo+step*float64(i), 'f', -1, 64))
		}
	}
	if len(o.Labels) != n {
		panic("choice: " + who("TickSlider", label) + " needs one label per tick")
	}
	root := ui.Column().BaseStyle(s.Gap(4)).Style(s.Width(s.Fill))
	return root.Children(func() {
		slider, held := ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: step}).Label(label), ui.NewSignal(false)
		slider.BaseStyle(railBase).Style(s.Width(s.Fill)).OnPointer(func(ev ui.PointerEvent) {
			if ev.Button == 0 && ev.Kind != ui.PointerMove {
				held.Set(ev.Kind == ui.PointerPress)
			}
		})
		rail(slider, fraction(value, lo, hi), held, false, nil)
		edited(slider, sound.Tick, func() {
			root.SetChanged()
			kit.Log("TickSlider", "changed", "value", value.Peek())
		})
		ui.Box().BaseStyle(s.Height(28), s.Padding(0, 10)).Style(s.Width(s.Fill)).Children(func() {
			ui.Box().Style(filled).Children(func() {
				for i, name := range o.Labels {
					at := func() bool { return int(math.Round((value.Get()-lo)/step)) == i }
					ui.Box().Style(s.Position(s.Absolute), s.InsetStart(s.Percent(float32(i)*100/float32(n-1))), s.Top(0), s.Size(0, 0)).Children(func() {
						ui.Box().BaseStyle(s.Height(6)).Style(tickMark)
						ui.Text(name).Style(tickName, s.FontSize(kit.Rem(0.8)), s.Top(kit.Space(2)), s.When(at, s.TextColor(s.Palette.Accent)))
					})
				}
			})
		})
	})
}
