package media

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TunerOptions tune a Tuner.
type TunerOptions struct {
	// Step is one detent; zero gives 0.1.
	Step float64
	// Format writes the frequency; "%.1f MHz" when empty.
	Format string
}

// Tuner is a dial over a sliding band.
func Tuner(label string, freq *ui.Signal[float64], lo, hi float64, o TunerOptions) ui.Element {
	if o.Step == 0 {
		o.Step = 0.1
	}
	def(&o.Format, "%.1f MHz")
	places := max(0, int(math.Ceil(-math.Log10(o.Step)-1e-9)))
	root := ui.Row().Style(wide, s.Gap(kit.Space(4)))
	return root.Children(func() {
		choice.Knob(label, freq, lo, hi, choice.KnobOptions{Step: o.Step, Format: fmt.Sprintf("%%.%df", places)}).
			OnChange(func() { root.SetChanged() })
		ui.Column().BaseStyle(s.Gap(8)).Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf(o.Format, freq.Get()) }).ContentTransition(ui.ContentTransition{}).Style(bold, s.FontSize(kit.Rem(1.6)))
			band := ui.Box().BaseStyle(s.Height(48)).Style(wide, s.Radius(kit.Radius(1)), sunk, edged)
			at := ui.AnimateTo(func() float32 { return float32((freq.Get() - lo) / o.Step) }, ui.Snappy)
			band.Draw(rounded(func(p *ui.Painter, r ui.Rect) { drawBand(p, r, at.Peek(), lo, hi, o.Step, places) }))
			repaints(band, at)
		})
	})
}

// drawBand draws the marks around the needle at step at.
func drawBand(p *ui.Painter, r ui.Rect, at float32, lo, hi, step float64, places int) {
	t, mid := p.Theme(), r.X+r.W/2
	gap, needle, steps := t.Space(1.5), t.Space(0.5), int(math.Round((hi-lo)/step))
	for k := max(0, int(math.Floor(float64(at-r.W/2/gap)))); k <= steps; k++ {
		x := mid + (float32(k)-at)*gap
		if x > r.X+r.W {
			break
		}
		tall, v := r.H*0.25, lo+float64(k)*step
		if int(math.Round(v/step))%10 == 0 {
			tall = r.H * 0.45
			text := p.ShapeText(fmt.Sprintf("%.*f", places, v), s.FontSize(t.Rem(0.65)), 0)
			p.Text(text, x+t.Space(0.75), r.Y+t.Space(1), t.TextMuted)
		}
		p.Fill(ui.Rect{X: x - 0.5, Y: r.Y + r.H - tall, W: 1, H: tall}, t.TextMuted, 0)
	}
	p.Fill(ui.Rect{X: mid - needle/2, Y: r.Y, W: needle, H: r.H}, t.Accent, needle/2)
}
