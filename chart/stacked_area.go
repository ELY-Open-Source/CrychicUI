package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StackedAreaOptions tune a StackedArea.
type StackedAreaOptions = LineOptions

// StackedArea piles filled series on each other.
func StackedArea[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o StackedAreaOptions) ui.Element {
	return lines(label, list[string](labels), list[Series](series), at, look{curve: mc.CurveMonotone, fill: true, stack: true, h: o.Height, format: o.Format, comp: "StackedArea"})
}
