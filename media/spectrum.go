package media

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpectrumOptions tune a Spectrum.
type SpectrumOptions struct {
	// Bars counts the bands; zero gives 24.
	Bars int
	// Height of the bars; zero gives the default.
	Height float32
}

// Spectrum moves its bars like a spectrum while playing.
func Spectrum[B ui.BoolValue](label string, playing B, o SpectrumOptions) ui.Element {
	if label == "" || o.Bars < 0 {
		panic(fmt.Sprintf("media: Spectrum %q needs a label and bars not negative", label))
	}
	if o.Bars == 0 {
		o.Bars = 24
	}
	height := size("Spectrum", label, o.Height, 20)
	hs := bands(o.Bars, flag("Spectrum", label, playing))
	box := ui.Box().Style(wide, s.Height(height)).Role(ui.RoleImage).Label(label)
	repaints(box, hs...)
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t, w := p.Theme(), r.W/float32(len(hs))
		for i, h := range hs {
			bh := max(t.Space(0.5), h.Peek()*r.H)
			p.Fill(ui.Rect{X: r.X + float32(i)*w + w*0.15, Y: r.Y + r.H - bh, W: w * 0.7, H: bh}, blend(t, float32(i)/float32(len(hs))), w*0.2)
		}
	}))
}

// blend runs from the accent to the success color.
func blend(t *ui.Theme, k float32) s.Color { return t.Resolve(t.Accent).Mix(t.Resolve(t.Success), k) }
