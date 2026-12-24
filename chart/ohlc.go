package chart

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// OHLCOptions tune an OHLC.
type OHLCOptions = CandlesOptions

// OHLC ticks open and close on range lines.
func OHLC[K ui.ListValue[Candle]](label string, candles K, at *ui.Signal[int], o OHLCOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: open %s, high %s, low %s, close %s")
	read := list[Candle](candles)
	data := laid("OHLC", label, at, func(b board) int { return b.n }, func() board {
		candles := read()
		labels, lo, hi := ohlc("OHLC", label, candles)
		b := board{n: len(candles)}
		x, y := mc.NewBand(labels...).Padding(0.35, 0.15), mc.NewLinear(lo, hi).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, k := range candles {
			b.tags, b.notes = append(b.tags, k.tint()), append(b.notes, worded(o, k))
			b.put(fmt.Sprint(i), float64(y.At(k.Open)), float64(y.At(k.High)), float64(y.At(k.Low)), float64(y.At(k.Close)),
				float64(x.At(i)), float64(x.Width()/2))
		}
		return b
	})
	st := newStage(data, at, func(b board) sheet { return b.places })
	return traced(label, "OHLC", o.Height, st, func(b board) []float32 { return b.places.column(4) }, func(b board, i int) string { return nth(b.notes, i) }, func(p *ui.Painter, r ui.Rect, b board, now scene) {
		grid(p, r, b.axes)
		for i, v := range now.rows {
			ink := now.faded(tone(now.t, b.tags[i]), i, 0.4)
			mid, w := mc.X(r, float32(v[4])), float32(v[5])*r.W
			y := func(k int) float32 { return mc.Y(r, lerp((v[0]+v[3])/2, v[k], now.g)) }
			p.Line(mid, y(1), mid, y(2), 2, ink)
			p.Line(mid-w, y(0), mid, y(0), 2, ink)
			p.Line(mid, y(3), mid+w, y(3), 2, ink)
		}
	}, nil)
}
