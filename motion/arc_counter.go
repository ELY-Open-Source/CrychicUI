package motion

import (
	"fmt"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ArcCounterOptions tune an ArcCounter.
type ArcCounterOptions struct {
	// Format writes the number; "%.0f" when empty.
	Format string
}

var climb = ui.Animation{Duration: 800 * time.Millisecond, Ease: ui.EaseOut}

// ArcCounter draws an arc to value of total, counting inside.
func ArcCounter[V ui.FloatValue](label string, value V, total float64, o ArcCounterOptions) ui.Element {
	const want = "motion: ArcCounter needs a label and 0 ≤ value ≤ total"
	read := number("ArcCounter", value)
	finite("ArcCounter", total)
	if label == "" || total <= 0 {
		panic(want)
	}
	if o.Format == "" {
		o.Format = "%.0f"
	}
	now := ui.NewMemo(func() float64 {
		v := read()
		if v < 0 || v > total {
			panic(want)
		}
		return v
	})
	k := ui.NewAnimated(0, climb)
	ui.Watch(now.Get, func(v, _ float64) { k.Set(float32(v / total)) })
	root := ui.Box().BaseStyle(centered, s.Size(96)).Style(s.NoShrink(true)).Role(ui.RoleMeter).Label(label).Range(0, total, now)
	ui.Effect(func() {
		k.Get()
		root.Repaint()
	})
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		w := p.Theme().Space(2)
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, (r.W-w)/2
		var track, arc ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		if v := k.Peek(); v > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, v), w, s.Palette.Accent) })
		}
	})
	return root.Children(func() {
		ui.Text(func() string {
			shown := float64(k.Get()) * total
			if k.Settled() {
				shown = now.Get()
			}
			return fmt.Sprintf(o.Format, shown)
		}).Style(bold, s.FontSize(kit.Rem(1.25)), s.FontFeatures("tnum"))
	})
}
