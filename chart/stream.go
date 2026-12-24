package chart

import (
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StreamOptions tune a Stream.
type StreamOptions = LineOptions

// Stream stacks areas around a center line.
func Stream[L ui.ListValue[string], S ui.ListValue[Series]](label string, labels L, series S, at *ui.Signal[int], o StreamOptions) ui.Element {
	return lines(label, list[string](labels), list[Series](series), at, look{curve: mc.CurveMonotone, fill: true, stack: true, center: true, h: o.Height, format: o.Format, comp: "Stream"})
}
