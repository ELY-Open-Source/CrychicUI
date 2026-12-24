package chart

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// GaugeChartOptions tune a GaugeChart.
type GaugeChartOptions struct {
	// Bands are rising band tops: green, amber, red.
	Bands []float64
	Size  float32
	// Format prints the value; "%g" when empty.
	Format string
}

var gaugeBase = s.Of(s.Gap(4), s.Align(s.Center))

// GaugeChart is a half arc with bands and a needle.
func GaugeChart[V ui.FloatValue](label string, value V, lo, hi float64, o GaugeChartOptions) ui.Element {
	def(&o.Format, "%g")
	read := number(value)
	now := ui.NewMemo(func() float64 {
		v := read()
		if label == "" {
			panic("chart: GaugeChart needs a label")
		}
		finite("GaugeChart", label, append([]float64{v, lo, hi}, o.Bands...)...)
		if hi <= lo || v < lo || v > hi {
			panic(fmt.Sprintf("chart: GaugeChart %q needs lo < hi holding the value", label))
		}
		for i, b := range o.Bands {
			if b <= lo || b > hi || (i > 0 && b <= o.Bands[i-1]) {
				panic(fmt.Sprintf("chart: GaugeChart %q bands must rise within lo to hi", label))
			}
		}
		return v
	})
	now.Peek()
	size, extra := side("GaugeChart", label, o.Size, 56), kit.Space(2)
	return ui.Column().BaseStyle(gaugeBase).Children(func() {
		needle := newGlide(func() sheet { return sheet{rows: [][]float64{{(now.Get() - lo) / (hi - lo)}}} }, ui.Bouncy)
		g := grow()
		box := ui.Box().Style(s.NoShrink(true), s.Width(size), s.Height(func() float32 { return size()/2 + extra() })).
			Role(ui.RoleMeter).Label(label).Range(lo, hi, now).
			Tooltip(func() string { return fmt.Sprintf("%s: "+o.Format, label, now.Get()) })
		box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			t := p.Theme()
			cx, cy, outer := r.X+r.W/2, r.Y+r.W/2, r.W/2-t.Space(1)
			inks := []s.Color{t.Success, t.Warning, t.Danger}
			arc := func(a, b float64, ink s.Color) {
				turned := mc.Slice{Start: -math.Pi/2 + math.Pi*(a-lo)/(hi-lo), End: -math.Pi/2 + math.Pi*(b-lo)/(hi-lo)}
				p.FillPath(mc.Sector(cx, cy, outer*0.78, outer, turned), ink)
			}
			from := lo
			for i, b := range o.Bands {
				arc(from, b, inks[min(i, 2)].Alpha(0.75))
				from = b
			}
			rest := t.Border
			if len(o.Bands) > 0 {
				rest = inks[min(len(o.Bands), 2)].Alpha(0.75)
			}
			arc(from, hi, rest)
			x, y := mc.Polar(cx, cy, outer*0.9, -math.Pi/2+math.Pi*needle.peek()[0][0]*float64(g.Peek()))
			var hand ui.Path
			hand.MoveTo(cx, cy).LineTo(x, y)
			p.StrokePath(&hand, 3, t.Text)
			p.FillPath(new(ui.Path).Circle(cx, cy, t.Space(1.5)), t.Text)
		}))
		ui.Effect(func() {
			needle.get()
			g.Get()
			box.Repaint()
		})
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, now.Get()) }).Style(s.FontSize(kit.Rem(1.3)), s.FontWeight(s.Bold))
	})
}
