package layout

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layers stacks layers on one box; each fades in turn.
func Layers[T any, K comparable, V ui.ListValue[T]](layers V, key func(T) K, layer func(T)) ui.Element {
	need("Layers", "layers", layers)
	need("Layers", "layer", layer)
	list := kit.List[T](layers)
	read := func() []T {
		all := list()
		if len(all) == 0 {
			panic("layout: Layers needs a layer")
		}
		return all
	}
	return ui.Box().Children(func() {
		each("Layers", read, key, func(it T) {
			// The first layer alone gives the box its size.
			b := ui.Box().Style(s.When(func() bool { return index(list(), key, it) > 0 }, covered))
			delay := time.Duration(index(ui.Untrack(list), key, it)) * 80 * time.Millisecond
			kit.Arrive(b, kit.From{Fade: 1}, delay).Children(func() { layer(it) })
		})
	})
}
