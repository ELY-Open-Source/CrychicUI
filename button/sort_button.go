package button

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortDirection is the order a SortButton selects.
type SortDirection int

// Sort directions.
const (
	SortNone SortDirection = iota
	SortAscending
	SortDescending
)

// SortButton cycles none, ascending and descending.
func SortButton[L ui.StringValue](label L, direction *ui.Signal[SortDirection]) ui.Element {
	const bad = "button: SortButton needs a valid direction"
	if direction == nil {
		panic(bad)
	}
	root := textBase("SortButton", label).Style(surface)
	return kit.OnClick(root, sound.Tick, func() {
		direction.Set((direction.Peek() + 1) % 3)
		kit.Log("SortButton", "changed", "direction", direction.Peek())
		root.SetChanged()
	}).Children(func() {
		words(label)
		swapping(func() string {
			switch direction.Get() {
			case SortNone:
				return "arrow-up-down"
			case SortAscending, SortDescending:
				return "arrow-up"
			}
			panic(bad)
		}).Style(snappy, s.When(func() bool { return direction.Get() == SortDescending }, s.Rotate(180)))
	})
}
