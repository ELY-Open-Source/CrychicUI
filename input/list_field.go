package input

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListFieldOptions tune a ListField.
type ListFieldOptions struct {
	// Add and Item are caller copy.
	Add, Item string
}

// ListField edits rows of strings with add and remove.
func ListField(label string, items *ui.Signal[[]string], o ListFieldOptions) ui.Element {
	if items == nil {
		panic("input: ListField needs items")
	}
	def(&o.Add, "Add item")
	def(&o.Item, "Item")
	root := stack(8)
	return root.Children(func() {
		caption(label)
		each(items, func(i int) {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, gliding).Children(func() {
				whole := func() string { return item(items, i) }
				text := part(whole)
				in := themed(text, o.Item)
				in.Label(o.Item).Style(s.Grow(1))
				forwardPart(root, in.Element, text, whole, func() { put(items, i, text.Peek()) })
				iconButton("Remove "+o.Item, icon.Must("x"), 8, sound.Delete, func() {
					drop(items, i)
					root.SetChanged()
					kit.Log("ListField", "removed", "count", len(items.Peek()))
				})
			})
		})
		cardButton("plus", o.Add, fieldPad, sound.Pop, func() {
			push(items, "")
			root.SetChanged()
			kit.Log("ListField", "added", "count", len(items.Peek()))
		})
	})
}
