package motion

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollReveal raises each row in as it first shows.
func ScrollReveal[T any, K comparable, V ui.ListValue[T]](items V, key func(T) K, row func(T)) ui.Element {
	if row == nil {
		panic("motion: ScrollReveal needs n ≥ 0 and a row")
	}
	all, rise := follow("ScrollReveal", list[T]("ScrollReveal", items), key), kit.Space(4)
	return ui.Column().BaseStyle(s.Gap(8)).Children(func() {
		each(all, func(_ K, at func() spot[T]) {
			w, k := ui.Box(), ui.NewAnimated(0, ui.Smooth)
			ui.Watch(w.InView(ui.InViewOptions{}).Get, func(in, _ bool) {
				if in {
					k.Set(1)
				}
			})
			w.Children(func() { ui.Box().Style(rising(k.Get, rise)).Children(inner(at, key, row)) })
		})
	})
}
