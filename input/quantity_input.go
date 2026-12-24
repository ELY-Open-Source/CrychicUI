package input

import (
	"strconv"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// QuantityInputOptions tune a QuantityInput.
type QuantityInputOptions struct {
	// Min and Max bound the quantity.
	Min, Max int
}

// QuantityInput is minus, a rolling value and plus.
func QuantityInput(label string, value *ui.Signal[int], o QuantityInputOptions) ui.Element {
	if value == nil {
		panic("input: QuantityInput needs a value")
	}
	if o.Max == 0 {
		o.Max = 99
	}
	if o.Min > o.Max {
		panic("input: QuantityInput needs a valid range")
	}
	var root ui.Element
	root = stepper(label, func() string {
		v := value.Get()
		if v < o.Min || v > o.Max {
			panic("input: QuantityInput needs a valid range")
		}
		return strconv.Itoa(v)
	}, func(way int) {
		v := value.Peek()
		if way > 0 && v == o.Max || way < 0 && v == o.Min {
			return
		}
		value.Set(v + way)
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("QuantityInput", "changed", "value", v+way)
	})
	return root
}
