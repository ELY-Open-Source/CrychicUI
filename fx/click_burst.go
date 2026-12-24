package fx

import (
	"math"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// ClickBurstOptions are a ClickBurst's optional knobs.
type ClickBurstOptions struct {
	// OnClick runs after each click's burst starts.
	OnClick func()
}

// ClickBurst bursts particles from each click over content.
func ClickBurst(o ClickBurstOptions, content func()) ui.Element {
	const n = 12
	click := touch{name: "ClickBurst", cue: sound.Pop, life: 600 * time.Millisecond, onClick: o.OnClick}
	return taps(content, click, func(p *ui.Painter, x, y, k float32) {
		t := p.Theme()
		cols, out := palette(t), t.Space(10)*(1-(1-k)*(1-k)*(1-k))
		for j := range n {
			a := 2 * math.Pi * (float64(j)/n + 0.04*float64(rnd(j, 1)))
			var dot ui.Path
			p.FillPath(dot.Circle(x+out*float32(math.Cos(a)), y+out*float32(math.Sin(a)), t.Space(0.75)*(1-k)),
				cols[j%len(cols)].Alpha(1-k))
		}
	})
}
