package button

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldButtonOptions tune a HoldButton.
type HoldButtonOptions struct {
	// Duration is the required hold time.
	Duration time.Duration
}

// HoldButton fills while held and fires when full.
func HoldButton[L ui.StringValue](label L, onComplete func(), o HoldButtonOptions) ui.Element {
	if o.Duration < 0 {
		panic("button: HoldButton duration must be positive")
	}
	if o.Duration == 0 {
		o.Duration = time.Second
	}
	b := textBase("HoldButton", label).Style(surface, s.Overflow(s.Clip))
	needs("HoldButton", label, "onComplete", onComplete)
	c := ui.Current()
	held, stop := ui.NewSignal(false), func() {}
	ui.OnCleanup(func() { stop() })
	hold := func(on bool) {
		if on == held.Peek() {
			return
		}
		held.Set(on)
		stop()
		if on {
			stop = c.After(o.Duration, func() {
				sound.Play(sound.Success)
				kit.Log("HoldButton", "completed")
				onComplete()
			})
		}
	}
	shown := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Animation{Duration: o.Duration, Ease: ui.Linear})
	fills(b, shown, 0.25)
	return b.OnPress(hold).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerMove && ev.Button == 0 {
			hold(over(b, ev.X, ev.Y))
		}
	}).Children(func() { words(label) })
}
