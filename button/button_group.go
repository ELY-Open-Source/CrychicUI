package button

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Item is one choice of a list, keyed by ID.
type Item struct{ ID, Label string }

var segmentLook = s.Of(s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.TextColor(s.Palette.Text), reacting,
	s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)))

// ButtonGroup joins buttons and selects one with a tap cue.
func ButtonGroup(items []Item, selected *ui.Signal[string]) ui.Element {
	const bad = "button: ButtonGroup needs items and a valid selection"
	if len(items) == 0 || selected == nil {
		panic(bad)
	}
	kit.Unique(items, itemID, "button: ButtonGroup")
	ui.Effect(func() {
		if id := selected.Get(); !slices.ContainsFunc(items, func(it Item) bool { return it.ID == id }) {
			panic(bad)
		}
	})
	root := ui.Row().Style(start)
	return root.Children(func() {
		for i, item := range items {
			b := textBase("ButtonGroup", item.Label).Style(segmentLook).
				Checked(func() bool { return selected.Get() == item.ID })
			first, last := unit(i == 0), unit(i == len(items)-1)
			b.Style(corners(first, last, last, first), s.BorderWidth(1, first, 1, 1))
			kit.OnClick(b, sound.Tap, func() {
				if selected.Peek() == item.ID {
					return
				}
				selected.Set(item.ID)
				kit.Log("ButtonGroup", "selected", "index", i)
				root.SetChanged()
			}).Children(func() { words(item.Label) })
		}
	})
}
