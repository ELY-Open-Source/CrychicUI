package form

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// NumberRangeOptions tune a NumberRange.
type NumberRangeOptions struct {
	// From and To name the two inputs.
	From, To string
}

// NumberRange edits low and high, pushing one to keep order.
func NumberRange(label string, low, high *ui.Signal[float64], lo, hi, step float64, o NumberRangeOptions) ui.Element {
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if label == "" || low == nil || high == nil || !finite(lo) || !finite(hi) || !finite(step) || lo >= hi || step <= 0 {
		panic(fmt.Sprintf("form: NumberRange %q needs values and finite lo < hi, step > 0", label))
	}
	ui.Effect(func() {
		if a, b := low.Get(), high.Get(); !(lo <= a && a <= b && b <= hi) {
			panic(fmt.Sprintf("form: NumberRange %q needs %v <= low %v <= high %v <= %v", label, lo, a, b, hi))
		}
	})
	def(&o.From, "From")
	def(&o.To, "To")
	root := kit.Arrive(stack(), kit.From{Y: 8, Fade: 1}, 0)
	// bound pushes other along once v passes it.
	bound := func(v, other *ui.Signal[float64], name string) {
		ui.NumberInput(v, lo, hi, step).Label(name).Style(share).OnChange(func() {
			if low.Peek() > high.Peek() {
				other.Set(v.Peek())
			}
			sound.Play(sound.Tick)
			root.SetChanged()
			kit.Log("NumberRange", "changed")
		})
	}
	return root.Children(func() {
		FieldGroup(label, FieldGroupOptions{}, func() {
			line().Children(func() {
				bound(low, high, o.From)
				kit.Muted("–")
				bound(high, low, o.To)
			})
		})
	})
}
