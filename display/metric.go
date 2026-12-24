package display

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/egoist/mygo/ui"
)

// Metric is a rolling value with a caller's unit.
func Metric[V ui.FloatValue](value V, unit string) ui.Element {
	if unit == "" {
		panic("display: Metric needs a unit")
	}
	shown := formatNumber(number(value, named("Metric", unit), "value"))
	return kit.Numeric(func() string { return shown() + " " + unit })
}
