package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// AreaOptions tune an Area.
type AreaOptions = LineOptions

// Area fills under each line series.
func Area[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o AreaOptions) ui.Element {
	return lines(label, list[string](labels), list[Series](series), at, look{curve: mc.CurveMonotone, fill: true, h: o.Height, format: o.Format, comp: "Area"})
}
