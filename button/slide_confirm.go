package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlideConfirmOptions tune a SlideConfirm.
type SlideConfirmOptions struct {
	// Width is the track width in DIPs.
	Width float32
}

var (
	trackBase = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(40), s.Padding(4), s.Gap(4))
	trackLook = s.Of(start, surface, s.Radius(999), s.Overflow(s.Clip))
	thumbBase = s.Of(centered, s.Size(32, 32))
	thumbLook = s.Of(s.Radius(999), s.TextColor(s.Palette.AccentText), s.Background(s.Palette.Accent),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true}))
)

// SlideConfirm confirms only when its thumb reaches the end.
func SlideConfirm[L ui.StringValue](label L, onConfirm func(), o SlideConfirmOptions) ui.Element {
	needsLabel("SlideConfirm", label)
	needs("SlideConfirm", label, "onConfirm", onConfirm)
	if o.Width == 0 {
		o.Width = 256
	}
	inset, size := kit.Space(1), kit.Space(8)
	limit := func() float32 { return o.Width - 2*inset() - size() }
	bounds := &ui.Rect{}
	// shown is where the thumb is, rest where it goes.
	rest, shown := ui.NewSignal(ui.Point{}), ui.NewSignal(ui.Point{})
	dragging, confirmed := ui.NewSignal(false), ui.NewSignal(false)
	ui.Watch(limit, func(end, _ float32) {
		if !(end > 0) {
			panic("button: SlideConfirm width is too small")
		}
		bounds.W = end
		if confirmed.Peek() {
			rest.Set(ui.Point{X: end})
		}
	})
	ui.Watch(func() bool { return !dragging.Get() && min(rest.Get().X, shown.Get().X) >= limit()-0.5 }, func(there, _ bool) {
		if !there || confirmed.Peek() {
			return
		}
		confirmed.Set(true)
		sound.Play(sound.Success)
		kit.Log("SlideConfirm", "confirmed")
		onConfirm()
	})
	return ui.Box().BaseStyle(trackBase).Style(trackLook, s.Width(o.Width)).Children(func() {
		ui.Box().BaseStyle(thumbBase).Style(thumbLook, s.When(confirmed, s.Background(s.Palette.Success))).
			Disabled(confirmed).
			Draggable(rest, ui.DraggableOptions{Axis: s.Horizontal, Bounds: bounds, Rigid: true, Animation: ui.Snappy,
				Dragging: dragging, Shown: shown, Snap: func(ui.Point) ui.Point {
					// Snap's own point counts the throw, which must not confirm.
					if shown.Peek().X >= bounds.W*0.8 {
						return ui.Point{X: bounds.W}
					}
					return ui.Point{}
				}}).
			Children(func() { swapping(pick(confirmed, "check", "chevron-right")) })
		ui.Text(label).Style(s.Grow(1), s.TextAlign(s.Center))
	})
}
