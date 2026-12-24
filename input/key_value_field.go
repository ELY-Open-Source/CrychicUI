package input

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyValueRow is one key and value input row.
type KeyValueRow struct{ Key, Value string }

// KeyValueFieldOptions tune a KeyValueField.
type KeyValueFieldOptions struct {
	// Add, Key and Value are caller copy.
	Add, Key, Value string
}

// KeyValueField edits rows of keys and values.
func KeyValueField(rows *ui.Signal[[]KeyValueRow], o KeyValueFieldOptions) ui.Element {
	if rows == nil {
		panic("input: KeyValueField needs rows")
	}
	def(&o.Add, "Add row")
	def(&o.Key, "Key")
	def(&o.Value, "Value")
	root := stack(8)
	return root.Children(func() {
		each(rows, func(i int) {
			ui.Box().BaseStyle(across, s.Gap(8)).Style(filled, gliding).Children(func() {
				half := func(label string, of func(r *KeyValueRow) *string) {
					whole := func() string {
						r := item(rows, i)
						return *of(&r)
					}
					text := part(whole)
					in := themed(text, label)
					in.Label(label).Style(s.Grow(1), s.Basis(0))
					forwardPart(root, in.Element, text, whole, func() {
						r := rows.Peek()[i]
						*of(&r) = text.Peek()
						put(rows, i, r)
					})
				}
				half(o.Key, func(r *KeyValueRow) *string { return &r.Key })
				half(o.Value, func(r *KeyValueRow) *string { return &r.Value })
				iconButton("Remove row", icon.Must("x"), 8, sound.Delete, func() {
					drop(rows, i)
					root.SetChanged()
					kit.Log("KeyValueField", "removed", "count", len(rows.Peek()))
				})
			})
		})
		cardButton("plus", o.Add, fieldPad, sound.Pop, func() {
			push(rows, KeyValueRow{})
			root.SetChanged()
			kit.Log("KeyValueField", "added", "count", len(rows.Peek()))
		})
	})
}
