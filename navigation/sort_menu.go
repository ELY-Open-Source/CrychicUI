package navigation

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SortMenuOptions tune a SortMenu.
type SortMenuOptions struct {
	Ascending, Descending string
}

// SortMenu picks a sort key and direction; the arrow turns.
func SortMenu(label string, keys []string, key *ui.Signal[string], desc, open *ui.Signal[bool], o SortMenuOptions) ui.Element {
	bad := fmt.Sprintf("navigation: SortMenu %q needs keys, a key, a direction and open", label)
	if label == "" || len(keys) == 0 || key == nil || desc == nil || open == nil {
		panic(bad)
	}
	def(&o.Ascending, "Ascending")
	def(&o.Descending, "Descending")
	kit.Unique(keys, same, who("SortMenu", label))
	oneOf(bad, keys, key)
	m := dropdown("SortMenu", open)
	opening(m.Trigger.BaseStyle(menuBase), label, open.Get).Children(func() {
		ui.Text(key).Style(single).ContentTransition(ui.ContentTransition{})
		glyph("arrow-up").Style(snappy, s.When(desc, turned))
	})
	popup(m, 48, func() {
		for i, k := range keys {
			checked(m, k, func() bool { return key.Get() == k }, sound.Select, nil, func() {
				key.Set(k)
				kit.Log("SortMenu", "key", "value", i)
			})
		}
		m.Separator().Style(fill, s.Height(1), s.Background(s.Palette.Border))
		for i, name := range []string{o.Ascending, o.Descending} {
			checked(m, name, func() bool { return desc.Get() == (i == 1) }, sound.Select, nil, func() {
				desc.Set(i == 1)
				kit.Log("SortMenu", "direction", "value", i)
			})
		}
	})
	return m.Trigger
}
