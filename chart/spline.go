package chart

import (
	"github.com/egoist/mygo/ui"
)

// SplineOptions tune a Spline.
type SplineOptions = LineOptions

// Spline draws series as smooth curves through their points.
func Spline[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o SplineOptions) ui.Element {
	return lines(label, list[string](labels), list[Series](series), at, look{smooth: true, h: o.Height, format: o.Format, comp: "Spline"})
}
