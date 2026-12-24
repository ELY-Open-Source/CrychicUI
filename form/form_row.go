package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/egoist/mygo/ui"
)

// FormRow sets fields side by side, stacking them when narrow.
func FormRow(fields []func()) ui.Element {
	if len(fields) == 0 {
		panic("form: FormRow needs fields")
	}
	places := make([]int, len(fields))
	for i := range places {
		places[i] = i
	}
	least := kit.Rem(14 * float32(len(fields)))
	return layout.Responsive(func() float64 { return float64(least()) }, places, func(i int) int { return i },
		func(i int) { fields[i]() })
}
