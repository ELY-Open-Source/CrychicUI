package data

import (
	"time"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReorderListOptions tune a ReorderList.
type ReorderListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// gliding moves list rows to new places.
var gliding = ui.Animation{Duration: 260 * time.Millisecond}

// ReorderList rows drag, or move by Alt+arrows.
func ReorderList(label string, items *ui.Signal[[]string], o ReorderListOptions) ui.Element {
	bad := who("ReorderList", label) + " needs items"
	if label == "" || items == nil {
		panic(bad)
	}
	f := texts("ReorderList", label, bad, items)
	root := ui.Column().Style(filled, tall(o.Height))
	return root.Children(func() {
		reorder(root, label, "ReorderList", f, items, func(it string) {
			ui.Row().BaseStyle(across, s.Gap(8), s.Padding(8, 12)).Style(filled).Children(func() {
				glyph("grip-vertical").Style(muted)
				ui.Text(it).Style(single)
			})
		})
	})
}

// texts follows distinct texts, which are their own keys.
func texts[V ui.ListValue[string]](component, label, bad string, items V) feed[string, string] {
	return follow(who(component, label), bad, items, same, func(all []string) { unique(component, label, all, same) })
}

// reorder is a list whose rows the user moves.
func reorder(root ui.Element, label, component string, f feed[string, string], items *ui.Signal[[]string], row func(it string)) {
	chosen := ui.NewSignal("")
	place := func(rows []int, to int) {
		items.Set(move(items.Peek(), rows, to))
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log(component, "moved", "rows", len(rows), "to", to)
	}
	l := ui.List(f.all, same, func(it string, _ ui.ListRow) { row(it) }).Select(chosen).RowLabel(same).RowStyle(roundRow()).
		MoveAnimation(gliding).Reorder(place).Label(label).Style(filled, s.Grow(1))
	l.OnShortcut(ui.Alt, ui.KeyUp, func() {
		if at := f.index(chosen.Peek()); at > 0 {
			place([]int{at}, at-1)
		}
	}).OnShortcut(ui.Alt, ui.KeyDown, func() {
		if at := f.index(chosen.Peek()); at >= 0 && at < len(items.Peek())-1 {
			place([]int{at}, at+2)
		}
	})
}
