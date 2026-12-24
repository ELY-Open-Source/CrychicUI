package feedback

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressRingOptions tune a ProgressRing.
type ProgressRingOptions struct {
	// Format writes the percent; "%.0f%%" when empty.
	Format string
}

// ProgressRing is a circle whose arc draws to the value.
func ProgressRing[V ui.FloatValue](label string, value V, o ProgressRingOptions) ui.Element {
	v := fraction("ProgressRing", ui.Untrack(named("ProgressRing", label)), "value", value)
	def(&o.Format, "%.0f%%")
	arc := eases(v, ui.Smooth)
	root := ui.Box().BaseStyle(centered, s.Size(64, 64)).Role(ui.RoleProgress).Label(label).Range(0, 1, v)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		g := ringIn(r, r.W*6/64)
		g.arc(p, 0, 1, s.Palette.Border)
		g.arc(p, -90, arc.Peek(), s.Palette.Accent)
	})
	ui.Effect(func() {
		arc.Get()
		root.Repaint()
	})
	return root.Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, v.Get()*100) }).Style(bold)
	})
}
