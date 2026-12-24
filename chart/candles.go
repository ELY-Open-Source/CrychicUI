package chart

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Candle is a period's open, high, low and close.
type Candle struct {
	Label                  string
	Open, High, Low, Close float64
}

// CandlesOptions tune a Candles or an OHLC.
type CandlesOptions struct {
	// Height of the chart; zero gives the default.
	Height float32
	// Format prints a value; "%g" when empty.
	Format string
	// Tip words a candle: label, open, high, low, close.
	Tip string
}

// Candles draws bodies from open to close on wicks.
func Candles[K ui.ListValue[Candle]](label string, candles K, at *ui.Signal[int], o CandlesOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Tip, "%s: open %s, high %s, low %s, close %s")
	read := list[Candle](candles)
	return marked{comp: "Candles", h: o.Height,
		under: func(p *ui.Painter, r ui.Rect, b board, now scene) {
			grid(p, r, b.axes)
			for _, v := range now.rows {
				x := mc.X(r, float32(v[0]+v[1])/2)
				p.Line(x, mc.Y(r, lerp(v[4], v[5], now.g)), x, mc.Y(r, lerp(v[4], v[6], now.g)), 1, s.Palette.TextMuted)
			}
		},
		shape: func(v []float64, g float32) (x, y mc.Span) {
			x, y = tall(v, g)
			y.Hi = max(y.Hi, y.Lo+0.004)
			return x, y
		},
	}.show(label, at, func() board {
		candles := read()
		labels, lo, hi := ohlc("Candles", label, candles)
		b := board{n: len(candles)}
		x, y := mc.NewBand(labels...).Padding(0.35, 0.15), mc.NewLinear(lo, hi).Nice(4)
		b.left, b.bottom = y.Ticks(4), x.Ticks()
		for i, k := range candles {
			b.bar(fmt.Sprint(i), worded(o, k), i, k.tint(), x.Band(i), y.Span(min(k.Open, k.Close), max(k.Open, k.Close)),
				y.At((k.Open+k.Close)/2), float64(y.At(k.High)), float64(y.At(k.Low)))
		}
		return b
	})
}

func (k Candle) tint() int {
	if k.Close < k.Open {
		return fall
	}
	return rise
}

// ohlc checks candles and returns labels and the range.
func ohlc(comp, label string, candles []Candle) (labels []string, lo, hi float64) {
	if len(candles) == 0 {
		panic(fmt.Sprintf("chart: %s %q needs candles", comp, label))
	}
	lo, hi = candles[0].Low, candles[0].High
	for _, k := range candles {
		finite(comp, label, k.Open, k.High, k.Low, k.Close)
		if k.Low > min(k.Open, k.Close) || k.High < max(k.Open, k.Close) {
			panic(fmt.Sprintf("chart: %s %q candles need low and high around open and close", comp, label))
		}
		labels = append(labels, k.Label)
		lo, hi = min(lo, k.Low), max(hi, k.High)
	}
	named(comp, label, labels)
	if hi == lo {
		hi = lo + 1
	}
	return labels, lo, hi
}

// worded is a candle's tip in the caller's words.
func worded(o CandlesOptions, k Candle) string {
	f := func(v float64) string { return fmt.Sprintf(o.Format, v) }
	return fmt.Sprintf(o.Tip, k.Label, f(k.Open), f(k.High), f(k.Low), f(k.Close))
}
