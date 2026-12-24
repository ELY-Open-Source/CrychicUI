package choice

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shown      = s.Of(s.Scale(1), s.Opacity(1))
	bubbleLook = s.Of(s.NoWrap(true), snappy, s.Attach(s.AnchorTop, s.AnchorBottom), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background),
		s.Scale(0), s.Opacity(0), s.GroupHover(shown), s.GroupPressed(shown), s.GroupFocusWithin(shown))
)

// ValueSliderOptions tune a ValueSlider.
type ValueSliderOptions struct {
	// Step snaps the value; free when zero.
	Step float64
	// Format writes the bubble's value; "%.0f" when empty.
	Format string
}

// ValueSlider is a slider whose value bubble follows the knob.
func ValueSlider(label string, value *ui.Signal[float64], lo, hi float64, o ValueSliderOptions) ui.Element {
	sliderArgs("ValueSlider", label, value, lo, hi, o.Step)
	if o.Format == "" {
		o.Format = "%.0f"
	}
	root := ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: o.Step}).Label(label).Group().BaseStyle(railBase)
	rail(root, fraction(value, lo, hi), ticked(root, "ValueSlider", value), false, func() {
		ui.Text(func() string { return fmt.Sprintf(o.Format, value.Get()) }).BaseStyle(s.Padding(2, 8)).
			Style(bubbleLook, s.Top(kit.Space(-1.5)), s.Radius(kit.Radius(1)), s.FontSize(kit.Rem(0.85)))
	})
	return root
}
