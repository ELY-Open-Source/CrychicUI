package data

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnPicker shows, hides and reorders columns.
func ColumnPicker(label string, order *ui.Signal[[]string], hidden *ui.Set[string]) ui.Element {
	bad := who("ColumnPicker", label) + " needs columns and hidden ones"
	if label == "" || order == nil || hidden == nil || len(order.Peek()) == 0 {
		panic(bad)
	}
	f := texts("ColumnPicker", label, bad, order)
	root := ui.Column().Style(s.Width(kit.Space(64)))
	return root.Children(func() {
		reorder(root, label, "ColumnPicker", f, order, func(name string) {
			on := func() bool { return !hidden.Has(name) }
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(6, 8)).Style(filled).Children(func() {
				glyph("grip-vertical").Style(muted)
				checkbox(name, on, nil, func() {
					hidden.Toggle(name)
					root.SetChanged()
					kit.Log("ColumnPicker", "shown", "index", f.index(name), "on", !hidden.PeekHas(name))
				})
				ui.Text(name).Style(restLine, s.Opacity(func() float32 { return 0.5 + 0.5*unit(on()) }))
			})
		})
	})
}
