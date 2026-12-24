package fx

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// WaterRippleOptions are a WaterRipple's optional knobs.
type WaterRippleOptions struct {
	// OnClick runs after each click's ring starts.
	OnClick func()
}

// WaterRipple expands a ring from each click over content.
func WaterRipple(o WaterRippleOptions, content func()) ui.Element {
	click := touch{name: "WaterRipple", cue: sound.Drop, life: 800 * time.Millisecond, onClick: o.OnClick}
	return taps(content, click, func(p *ui.Painter, x, y, k float32) {
		t := p.Theme()
		var ring ui.Path
		p.StrokePath(ring.Circle(x, y, t.Space(16)*(1-(1-k)*(1-k))), t.Space(0.5), t.Accent.Alpha(0.6*(1-k)))
	})
}
