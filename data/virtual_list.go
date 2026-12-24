package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VirtualListOptions tune a VirtualList.
type VirtualListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// VirtualList builds rows in view; chosen may be nil.
func VirtualList[T any, K comparable, V ui.ListValue[T]](label string, items V, key func(T) K, chosen *ui.Signal[K], row func(item T), o VirtualListOptions) ui.Element {
	name := who("VirtualList", label)
	bad := name + " needs a row count, rows and a choice in range"
	if label == "" || row == nil {
		panic(bad)
	}
	f := follow(name, bad, items, key, nil)
	root := ui.Column().Style(filled, tall(o.Height))
	young := newcomers(f)
	return root.Children(func() {
		l := ui.List(f.all, key, func(it T, _ ui.ListRow) {
			r := ui.Row().BaseStyle(across, s.Padding(8, 12)).Style(filled)
			young.arrive(key(it), r, kit.From{Y: 8, Fade: 1}).Children(func() { row(it) })
		}).Label(label).Style(filled, s.Grow(1)).RowStyle(roundRow())
		if chosen == nil {
			l.Focusable()
			return
		}
		l.Select(chosen).OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("VirtualList", "chose", "index", f.index(chosen.Peek()))
		})
	})
}
