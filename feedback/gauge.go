package feedback

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GaugeOptions tune a Gauge.
type GaugeOptions struct {
	// Format writes the value; "%.0f" when empty.
	Format string
}

// Gauge is a half circle whose needle springs.
func Gauge[V ui.FloatValue](label string, value V, lo, hi float64, o GaugeOptions) ui.Element {
	const text = "feedback: Gauge needs a label and a value within finite lo < hi"
	if label == "" || !(lo < hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		panic(text)
	}
	needed("Gauge", label, "value", value)
	def(&o.Format, "%.0f")
	read := number(value)
	v := ui.NewMemo(func() float64 {
		x := read()
		if !(x >= lo && x <= hi) {
			panic(text)
		}
		return x
	})
	at := ui.AnimateTo(func() float32 { return float32((v.Get() - lo) / (hi - lo)) }, ui.Bouncy)
	root := ui.Column().BaseStyle(s.Align(s.Center), s.Width(144)).Style(atStart).Role(ui.RoleMeter).Label(label).Range(lo, hi, v)
	return root.Children(func() {
		dial := ui.Box().BaseStyle(s.Height(76)).Style(filled)
		dial.Draw(func(p *ui.Painter, r ui.Rect) {
			w, k := r.W/24, at.Peek()
			g := ring{r.X + r.W/2, r.Y + r.H - w, r.W/2 - w, w}
			g.arc(p, 180, 0.5, s.Palette.Border)
			g.arc(p, 180, 0.5*min(k, 1), s.Palette.Accent)
			x, y := g.at(g.r-w*2, 180+180*float64(k))
			var needle ui.Path
			p.StrokePath(needle.MoveTo(g.x, g.y).LineTo(x, y), w, s.Palette.Text)
			p.Fill(ui.Rect{X: g.x - w*1.5, Y: g.y - w*1.5, W: w * 3, H: w * 3}, s.Palette.Text, w*1.5)
		})
		ui.Effect(func() {
			at.Get()
			dial.Repaint()
		})
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, v.Get()) }).Style(bold, s.MarginTop(kit.Space(1)))
	})
}
