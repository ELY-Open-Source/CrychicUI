package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Band is one Equalizer slider; Gain is in dB.
type Band struct {
	ID, Name string
	Gain     *ui.Signal[float64]
}

// EqualizerOptions tune an Equalizer.
type EqualizerOptions struct {
	// Range bounds gains in dB; 12 by default.
	Range float64
	// Step snaps a gain; zero gives 1.
	Step float64
	// Height of a slider; zero gives the default.
	Height float32
}

// Equalizer edits band gains; the curve follows.
func Equalizer(label string, bands []Band, o EqualizerOptions) ui.Element {
	if label == "" || len(bands) == 0 {
		panic(fmt.Sprintf("media: Equalizer %q needs a label and one gain per band", label))
	}
	for _, b := range bands {
		if b.Gain == nil {
			panic(fmt.Sprintf("media: Equalizer %q needs a label and one gain per band", label))
		}
	}
	if o.Range == 0 {
		o.Range = 12
	}
	if o.Step == 0 {
		o.Step = 1
	}
	if !(o.Range > 0) || math.IsInf(o.Range, 0) || !(o.Step > 0) || math.IsInf(o.Step, 0) {
		panic(fmt.Sprintf("media: Equalizer %q range and step must be finite and above 0", label))
	}
	for _, b := range bands {
		if b.Name == "" {
			panic(fmt.Sprintf("media: Equalizer %q bands need names", label))
		}
	}
	listed("Equalizer", label, func() []Band { return bands }, func(b Band) string { return b.ID }, func([]Band) {})
	size("Equalizer", label, o.Height, 32)
	tall := o.Height
	root := group(ui.Column(), label).BaseStyle(s.Gap(12)).Style(wide)
	return root.Children(func() {
		gs := make([]*ui.Animated, len(bands))
		for i, b := range bands {
			gs[i] = ui.AnimateTo(func() float32 { return float32(b.Gain.Get() / o.Range) }, ui.Snappy)
		}
		curve := ui.Box().BaseStyle(s.Height(64)).Style(wide, s.Radius(kit.Radius(1)), sunk)
		curve.Draw(rounded(func(p *ui.Painter, r ui.Rect) { drawGains(p, r, gs) }))
		repaints(curve, gs...)
		ui.Row().Style(wide).Children(func() {
			for i, b := range bands {
				ui.Column().BaseStyle(s.Align(s.Center), s.Gap(4)).Style(share).Children(func() {
					sl := choice.VerticalSlider(b.Name, b.Gain, -o.Range, o.Range, choice.VerticalSliderOptions{Height: tall, Step: o.Step})
					if tall == 0 {
						sl.Style(s.Height(kit.Space(32)))
					}
					sl.OnChange(func() {
						root.SetChanged()
						kit.Log("Equalizer", "changed", "band", i)
					})
					kit.Muted(b.Name).Style(single, s.FontSize(kit.Rem(0.75)))
				})
			}
		})
	})
}

// drawGains runs a smooth curve through the gains.
func drawGains(p *ui.Painter, r ui.Rect, gs []*ui.Animated) {
	t, mid := p.Theme(), r.Y+r.H/2
	p.Fill(ui.Rect{X: r.X, Y: mid, W: r.W, H: 1}, t.Border, 0)
	at := func(i int) int { return max(0, min(len(gs)-1, i)) }
	x := func(i int) float32 { return r.X + r.W*(float32(at(i))+0.5)/float32(len(gs)) }
	y := func(i int) float32 { return mid - gs[at(i)].Peek()*r.H*0.42 }
	var line, area ui.Path
	line.MoveTo(r.X, y(0)).LineTo(x(0), y(0))
	area.MoveTo(r.X, mid).LineTo(r.X, y(0)).LineTo(x(0), y(0))
	for i := 0; i+1 < len(gs); i++ {
		c1x, c1y := x(i)+(x(i+1)-x(i-1))/6, y(i)+(y(i+1)-y(i-1))/6
		c2x, c2y := x(i+1)-(x(i+2)-x(i))/6, y(i+1)-(y(i+2)-y(i))/6
		line.CubeTo(c1x, c1y, c2x, c2y, x(i+1), y(i+1))
		area.CubeTo(c1x, c1y, c2x, c2y, x(i+1), y(i+1))
	}
	end := len(gs) - 1
	line.LineTo(r.X+r.W, y(end))
	area.LineTo(r.X+r.W, y(end)).LineTo(r.X+r.W, mid).Close()
	p.FillPath(&area, t.Accent.Alpha(0.15))
	p.StrokePath(&line, t.Space(0.5), t.Accent)
	d := t.Space(1.5)
	for i := range gs {
		p.Fill(ui.Rect{X: x(i) - d/2, Y: y(i) - d/2, W: d, H: d}, t.Accent, d/2)
	}
}
