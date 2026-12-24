package media

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaveformOptions tune a Waveform.
type WaveformOptions struct {
	// Height of the bars; zero gives the default.
	Height float32
}

// Waveform draws a clip's levels; the played part is tinted.
func Waveform[V ui.ListValue[float64], P ui.FloatValue](label string, levels V, played P, o WaveformOptions) ui.Element {
	bad := fmt.Sprintf("media: Waveform %q needs a label, levels and played from 0 to 1", label)
	read := kit.List[float64](levels)
	if label == "" || read == nil || len(ui.Untrack(read)) == 0 {
		panic(bad)
	}
	part := checked(number("Waveform", label, "played", played), func(v float64) bool { return v >= 0 && v <= 1 }, bad)
	all := ui.NewMemoFunc(func() []float64 {
		now := read()
		for _, v := range now {
			if !(v >= 0 && v <= 1) {
				panic(fmt.Sprintf("media: Waveform %q levels must be from 0 to 1", label))
			}
		}
		return now
	}, nil)
	height := size("Waveform", label, o.Height, 16)
	box := ui.Box().Style(wide, s.Height(height)).Role(ui.RoleMeter).Label(label).Range(0, 1, part)
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	at := ui.AnimateTo(func() float32 { return float32(part.Get()) }, ui.Snappy)
	ui.Effect(func() {
		all.Get()
		grow.Get()
		at.Get()
		box.Repaint()
	})
	return box.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
		t, vs := p.Theme(), all.Peek()
		n := float32(len(vs))
		w := r.W / n
		for i, v := range vs {
			ink := t.TextMuted.Alpha(0.35)
			if (float32(i)+0.5)/n <= at.Peek() {
				ink = t.Accent
			}
			bh := max(t.Space(0.5), float32(v)*r.H*grow.Peek())
			p.Fill(ui.Rect{X: r.X + float32(i)*w + w*0.2, Y: r.Y + (r.H-bh)/2, W: w * 0.6, H: bh}, ink, w*0.3)
		}
	}))
}
