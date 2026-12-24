package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// CounterButton increments a rolling count badge.
func CounterButton[L ui.StringValue](label L, count *ui.Signal[int]) ui.Element {
	const bad = "button: CounterButton needs a non-negative count"
	if count == nil {
		panic(bad)
	}
	root := textBase("CounterButton", label).Style(surface)
	return kit.OnClick(root, sound.Tick, func() {
		count.Set(count.Peek() + 1)
		kit.Log("CounterButton", "incremented", "count", count.Peek())
		root.SetChanged()
	}).Children(func() {
		words(label)
		tally(count, bad)
	})
}
