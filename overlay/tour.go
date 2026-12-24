package overlay

import (
	"fmt"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TourStep is one stop of a Tour.
type TourStep struct{ ID, Title, Text string }

// TourOptions tune a Tour.
type TourOptions struct {
	Back, Next, Done string
	// OnChange runs as the user turns to another step.
	OnChange func()
	// OnClose runs as the user ends it, with Done too.
	OnClose func()
}

// Tour spotlights anchors in turn, a card under each.
func Tour(label string, anchors []ui.Element, steps []TourStep, step *ui.Signal[string], open *ui.Signal[bool], o TourOptions) {
	bad := fmt.Sprintf("overlay: Tour %q needs an anchor per step, a step and open", label)
	if label == "" || len(steps) == 0 || len(anchors) != len(steps) || step == nil || open == nil {
		panic(bad)
	}
	if slices.ContainsFunc(steps, func(p TourStep) bool { return p.Title == "" }) {
		panic(fmt.Sprintf("overlay: Tour %q steps need titles", label))
	}
	for _, a := range anchors {
		nonNil("Tour", "anchor", a)
	}
	ids := idsOf(steps, func(p TourStep) string { return p.ID })
	identified(fmt.Sprintf("overlay: Tour %q", label), ids)
	oneOf(bad, ids, step, false)
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	p := turning("Tour", ids, step, sound.Tick, o.OnChange)
	shut := closer(open, o.OnClose)
	moved(open.Get, "Tour")
	ui.DialogBase(bound(open, o.OnClose), func(back, panel ui.Element) {
		ignoreHeld(panel)
		// The panel fills the window: no press is outside.
		panel.Label(label).Style(over)
		kit.Arrive(back, kit.From{Fade: 1}, 0)
		target := spotlight(panel, func() ui.Element { return anchors[p.index()] })
		ui.DynamicOn(p.index, func(i int) {
			card := ui.Column().BaseStyle(s.Width(288), s.Padding(16), s.Gap(8))
			card.Style(s.Position(s.Absolute), paper, shadow(8, 24, 0.2), s.Radius(kit.Radius(1)), under(card, target))
			kit.Arrive(card, kit.From{Y: 8, Fade: 1}, 0).Children(func() {
				kit.Muted(fmt.Sprintf("%d / %d", i+1, len(steps))).Style(s.FontSize(kit.Rem(0.8)))
				ui.Text(steps[i].Title).Style(bold)
				kit.Muted(steps[i].Text)
				ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
					p.buttons(o.Back, o.Next, func() {
						primary(o.Done, accent, func() {
							sound.Play(sound.Tick)
							shut()
						})
					})
				})
			})
		})
	})
}

// spotlight dims scrim around the target; it returns its place.
func spotlight(scrim ui.Element, target func() ui.Element) *ui.Signal[ui.Rect] {
	hole := ui.NewSignal(ui.Untrack(target).Bounds())
	type layout struct{ el, window ui.Size }
	window := ui.Current().Size()
	ui.WatchFunc(func() layout { return layout{target().Size().Get(), window.Get()} },
		func(_, _ layout) { hole.Set(target().Bounds()) }, nil)
	pad := kit.Space(2)
	side := func(read func(r ui.Rect) float32, pads float32) *ui.Animated {
		return ui.AnimateTo(func() float32 { return read(hole.Get()) + pads*pad() }, ui.Snappy)
	}
	x, y := side(func(r ui.Rect) float32 { return r.X }, -1), side(func(r ui.Rect) float32 { return r.Y }, -1)
	w, h := side(func(r ui.Rect) float32 { return r.W }, 2), side(func(r ui.Rect) float32 { return r.H }, 2)
	dim := kit.Shade(0.5)
	scrim.Draw(func(p *ui.Painter, b ui.Rect) {
		x, y, w, h := x.Peek(), y.Peek(), w.Peek(), h.Peek()
		p.Fill(ui.Rect{X: b.X, Y: b.Y, W: b.W, H: y - b.Y}, dim, 0)
		p.Fill(ui.Rect{X: b.X, Y: y + h, W: b.W, H: b.Y + b.H - y - h}, dim, 0)
		p.Fill(ui.Rect{X: b.X, Y: y, W: x - b.X, H: h}, dim, 0)
		p.Fill(ui.Rect{X: x + w, Y: y, W: b.X + b.W - x - w, H: h}, dim, 0)
	})
	ui.Effect(func() {
		for _, v := range []*ui.Animated{x, y, w, h} {
			v.Get()
		}
		scrim.Repaint()
	})
	return hole
}

// under places card below target, or above without room.
func under(card ui.Element, target *ui.Signal[ui.Rect]) s.Attr {
	size, window, gap := card.Size(), ui.Current().Size(), kit.Space(3)
	return s.Of(s.Left(func() float32 {
		r, w := target.Get(), size.Get().Width
		return max(4, min(r.X+r.W/2-w/2, window.Get().Width-w-4))
	}), s.Top(func() float32 {
		r, h, room := target.Get(), size.Get().Height, window.Get().Height
		y := r.Y + r.H + gap()
		if above := r.Y - gap() - h; y+h > room-4 && above >= 4 {
			return above
		}
		return max(4, min(y, room-h-4))
	}))
}
