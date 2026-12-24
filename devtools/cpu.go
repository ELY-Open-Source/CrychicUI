package devtools

import (
	"fmt"
	"math"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CPUOptions word the card; Core and Average are formats.
type CPUOptions struct{ Title, Core, Average string }

// CPU shows each core's load as a bar.
func CPU[V ui.ListValue[float64]](cores V, o CPUOptions) ui.Element {
	read := listed[float64](cores)
	now := checked(func() []float64 {
		all := read()
		if len(all) == 0 {
			panic("devtools: CPU needs cores")
		}
		for i, v := range all {
			if !finite(v) || v < 0 || v > 1 {
				panic(fmt.Sprintf("devtools: CPU core %d load %v is outside 0..1", i, v))
			}
		}
		return all
	})
	def(&o.Title, "CPU")
	def(&o.Core, "%d")
	def(&o.Average, "%d%% average")
	pct := func(v float64) int { return int(math.Round(v * 100)) }
	avg := func() float64 {
		var total float64
		for _, v := range now.Get() {
			total += v
		}
		return total / float64(len(now.Get()))
	}
	return card(ui.RoleGroup).Children(func() {
		kit.CardHead("cpu", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Average, pct(avg())) }, func() s.Color { return loadInk(avg()) })
		})
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), filled).Label(o.Title).
			Focusable().FocusRingOffset(-2)
		view.Children(func() {
			ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Gap(6), s.Padding(16)).Style(s.Grow(1), kept).Children(func() {
				arrive := kit.Stagger()
				places(func() int { return len(now.Get()) }, func(i int) {
					load := func() float64 { return nth(now.Get(), i) }
					col := ui.Column().BaseStyle(s.Gap(4), s.Align(s.Center), s.MinWidth(32)).Style(s.Grow(1), s.Basis(0))
					arrive(col).Children(func() {
						kit.Numeric(func() string { return fmt.Sprintf("%d%%", pct(load())) }).Style(rem(0.62), muted, kept)
						coreBar(fmt.Sprintf(o.Core, i+1), load)
						kit.Muted(fmt.Sprintf(o.Core, i+1)).Style(mono, rem(0.62), kept)
					})
				})
			})
		})
	})
}

// coreBar fills from the bottom to load.
func coreBar(label string, load func() float64) {
	round := kit.Radius(0.6)
	bar := ui.Box().BaseStyle(s.Height(96)).Style(filled, s.Radius(round), s.Background(s.Palette.SurfaceHover)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, load)
	h := ui.AnimateTo(func() float32 { return float32(load()) }, ui.Smooth)
	tone := ui.AnimateColorTo(func() s.Color { return loadInk(load()) }, ui.Snappy)
	ui.Effect(func() {
		h.Get()
		tone.Get()
		round()
		bar.Repaint()
	})
	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		k := ui.Untrack(round)
		kit.Inside(k, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*(1-h.Peek()), W: r.W, H: r.H * h.Peek()}, tone.Peek(), k)
		})(p, r)
	})
}
