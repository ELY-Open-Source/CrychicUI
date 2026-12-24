package chart

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// BulletOptions tune a Bullet.
type BulletOptions struct {
	// Bands are rising range tops behind the bar.
	Bands []float64
	// Format prints values; Target names the mark.
	Format, Target string
}

// Bullet sets a bar against a target and ranges.
func Bullet[V, T ui.FloatValue](label string, value V, target T, o BulletOptions) ui.Element {
	def(&o.Format, "%g")
	def(&o.Target, "target")
	now, aim := number(value), number(target)
	data := ui.NewMemoFunc(func() board {
		value, target := now(), aim()
		if label == "" {
			panic("chart: Bullet needs a label")
		}
		finite("Bullet", label, append([]float64{value, target}, o.Bands...)...)
		top := max(value, target, 0)
		for i, b := range o.Bands {
			if b <= 0 || (i > 0 && b <= o.Bands[i-1]) {
				panic(fmt.Sprintf("chart: Bullet %q bands must rise above zero", label))
			}
			top = max(top, b)
		}
		if value < 0 || target < 0 || top == 0 {
			panic(fmt.Sprintf("chart: Bullet %q values must be zero or more, one above", label))
		}
		x := mc.NewLinear(0, top).Nice(4)
		b := board{notes: []string{fmt.Sprintf("%s: "+o.Format+", %s "+o.Format, label, value, o.Target, target)}}
		b.bottom = x.Ticks(4)
		b.put("shown", float64(x.At(value)), float64(x.At(target)))
		// Bands jump with the scale; they do not spring.
		lo := float32(0)
		for _, v := range o.Bands {
			b.spans = append(b.spans, mc.Span{Lo: lo, Hi: x.At(v)})
			lo = x.At(v)
		}
		return b
	}, nil)
	data.Peek()
	st := newStage(data, nil, func(b board) sheet { return b.places })
	root := column()
	return root.Children(func() {
		plot(label, 0, sides(data), func(ui.Element) {
			for i := range o.Bands {
				ui.Box().Style(s.Background(s.Palette.TextMuted.Alpha(0.08+0.08*float32(len(o.Bands)-i))),
					s.Dynamic(func() s.Attr { return mc.RectStyle(data.Get().spans[i], mc.Span{Lo: 0, Hi: 1}) }))
			}
			tip := func() string { return data.Get().notes[0] }
			ui.Box().Style(s.Radius(kit.Radius(0.5)), s.Background(s.Palette.Accent), s.Dynamic(func() s.Attr {
				return mc.RectStyle(mc.Span{Hi: lerp(0, st.shown.row(0, 2)[0], st.g.Get())}, mc.Span{Lo: 0.3, Hi: 0.7})
			})).Label(tip).Tooltip(tip)
			ui.Box().Style(s.Background(s.Palette.Text), s.Dynamic(func() s.Attr {
				x := float32(st.shown.row(0, 2)[1])
				return mc.RectStyle(mc.Span{Lo: x, Hi: x}, mc.Span{Lo: 0.15, Hi: 0.85})
			}), s.MinWidth(3))
		}).Style(s.Height(kit.Space(14)))
	})
}
