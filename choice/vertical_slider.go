package choice

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VerticalSliderOptions tune a VerticalSlider.
type VerticalSliderOptions struct {
	// Height is the slider's length; 40 spacing units when zero.
	Height float32
	// Step snaps the value; free when zero.
	Step float64
}

// VerticalSlider is a slider rising from lo at the bottom.
func VerticalSlider(label string, value *ui.Signal[float64], lo, hi float64, o VerticalSliderOptions) ui.Element {
	sliderArgs("VerticalSlider", label, value, lo, hi, o.Step)
	if !(o.Height >= 0) || math.IsInf(float64(o.Height), 0) {
		panic("choice: " + who("VerticalSlider", label) + " needs a positive height")
	}
	root := ui.SliderBase(value, lo, hi, ui.SliderOptions{Orientation: ui.Vertical, Step: o.Step}).Label(label)
	if o.Height == 0 {
		root.BaseStyle(riseBase, s.Height(160))
	} else {
		root.BaseStyle(riseBase).Style(s.Height(o.Height))
	}
	rail(root, fraction(value, lo, hi), ticked(root, "VerticalSlider", value), true, nil)
	return root
}
