package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpinSize is a Spin's size step.
type SpinSize uint8

// The three Spin sizes.
const (
	SpinMedium SpinSize = iota
	SpinSmall
	SpinLarge
)

// SpinOptions tune a Spin.
type SpinOptions struct {
	// Size picks small, medium or large; medium when zero.
	Size SpinSize
}

// Spin is an arc turning around a faint ring.
func Spin(label string, o SpinOptions) ui.Element {
	named("Spin", label)
	if o.Size > SpinLarge {
		panic("feedback: unknown SpinSize")
	}
	size := [...]float32{SpinMedium: 24, SpinSmall: 16, SpinLarge: 40}[o.Size]
	return loader("Spin", label, size, size, func(p *ui.Painter, r ui.Rect) {
		g := ringIn(r, max(1.5, r.W/10))
		g.arc(p, 0, 1, s.Palette.Accent.Alpha(0.18))
		g.arc(p, float32(p.Now().UnixMilli()%800)/800*360, 0.28, s.Palette.Accent)
	})
}
