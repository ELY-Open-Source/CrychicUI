package motion

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StaggerOptions tune a Stagger.
type StaggerOptions struct {
	// Step delays each item after the one before; 40 ms.
	Step time.Duration
}

// Stagger lists items, each arriving a step later.
func Stagger[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, item func(T), o StaggerOptions) ui.Element {
	if item == nil || o.Step < 0 {
		panic("motion: Stagger needs n ≥ 0, an item and a positive Step")
	}
	if o.Step == 0 {
		o.Step = 40 * time.Millisecond
	}
	all := follow("Stagger", list[T]("Stagger", items), key)
	c, rise := ui.Current(), kit.Space(2)
	start := c.Now()
	return ui.Column().BaseStyle(s.Gap(8)).Children(func() {
		each(all, func(_ K, at func() spot[T]) {
			turn := start.Add(time.Duration(ui.Untrack(at).index) * o.Step)
			k := ui.Keyframes(arrive, ui.KeyframeOptions{Delay: max(turn.Sub(c.Now()), 0)})
			ui.Box().Style(rising(k.Get, rise)).Children(inner(at, key, item))
		})
	})
}
