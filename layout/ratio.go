package layout

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Ratio splits a row's width by weights; weights spring.
func Ratio[T any, K comparable, W ui.ListValue[float32]](weights W, items []T, key func(T) K, item func(T)) ui.Element {
	need("Ratio", "weights", weights)
	need("Ratio", "item", item)
	kit.Unique(items, key, "layout: Ratio")
	read := kit.List[float32](weights)
	share := ui.NewMemoFunc(func() []float32 {
		all, sum := slices.Clone(read()), float32(0)
		if len(all) == 0 || len(all) != len(items) {
			panic("layout: Ratio needs one weight per item")
		}
		for _, w := range all {
			if !finite(w) || w < 0 {
				panic("layout: Ratio weights must be finite and non-negative")
			}
			sum += w
		}
		if sum == 0 {
			panic("layout: Ratio weights sum to zero")
		}
		return all
	}, slices.Equal)
	// Without items nothing else reads the weights.
	ui.Effect(func() { share.Get() })
	return ui.Box().BaseStyle(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12)).Style(s.Width(s.Fill)).Children(func() {
		for i, it := range items {
			w := ui.AnimateTo(func() float32 { return share.Get()[i] }, ui.Snappy)
			ui.Column().Style(s.Basis(0), s.Overflow(s.ClipX), s.Grow(w.Get)).Children(func() { item(it) })
		}
	})
}
