package fx

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dips are the loop's dim spans: from, to, brightness.
var dips = [...][3]float32{{0.1, 0.12, 0.2}, {0.14, 0.16, 0.5}, {0.6, 0.62, 0.3}}

// Flicker shows text dimming in bursts like a failing sign.
func Flicker[V ui.StringValue](text V) ui.Element {
	return shining(text, 4*time.Second, func(p *ui.Painter, _ ui.Rect, k float32, words func(col s.Color)) {
		lit := float32(1)
		for _, d := range dips {
			if k >= d[0] && k < d[1] {
				lit = d[2]
			}
		}
		words(p.Theme().Accent.Alpha(lit))
	})
}
