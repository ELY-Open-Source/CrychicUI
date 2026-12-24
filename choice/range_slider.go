package choice

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeSliderOptions tune a RangeSlider.
type RangeSliderOptions struct {
	// Format writes both values; "%.0f" when empty.
	Format string
}

// RangeSlider is two knobs with rolling values above.
func RangeSlider(label string, low, high *ui.Signal[float64], lo, hi, step float64, o RangeSliderOptions) ui.Element {
	if low == nil || high == nil || !(step > 0) {
		panic("choice: " + who("RangeSlider", label) + " needs both values and a step")
	}
	sliderArgs("RangeSlider", label, low, lo, hi, step)
	sliderArgs("RangeSlider", label, high, lo, hi, step)
	needs(func() bool {
		a, b := low.Get(), high.Get()
		return a <= b && onStep(a, lo, step) && onStep(b, lo, step)
	}, who("RangeSlider", label)+" needs low <= high, both on the step")
	if o.Format == "" {
		o.Format = "%.0f"
	}
	root := ui.Column().BaseStyle(s.Gap(4)).Style(s.Width(s.Fill))
	written := func(v *ui.Signal[float64]) {
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, v.Get()) }).Style(s.TextColor(s.Palette.TextMuted))
	}
	return root.Children(func() {
		ui.Row().Children(func() {
			written(low)
			ui.Spacer()
			written(high)
		})
		edited(ui.RangeSlider(low, high, lo, hi, step).Label(label).Style(s.Width(s.Fill)), sound.Tick, func() {
			root.SetChanged()
			kit.Log("RangeSlider", "changed", "low", low.Peek(), "high", high.Peek())
		})
	})
}
