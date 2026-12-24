package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StepLineOptions tune a StepLine.
type StepLineOptions = LineOptions

// StepLine draws series in steps.
func StepLine[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o StepLineOptions) ui.Element {
	return lines(label, list[string](labels), list[Series](series), at, look{curve: mc.CurveStepAfter, h: o.Height, format: o.Format, comp: "StepLine"})
}
