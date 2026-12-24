package color

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HexFieldOptions tune a HexField.
type HexFieldOptions struct {
	// Invalid shows under text that is no hex color.
	Invalid string
}

// HexField edits a color as hex beside its swatch.
func HexField(label string, value *ui.Signal[s.Color], o HexFieldOptions) ui.Element {
	if label == "" || value == nil {
		panic("color: HexField needs a label and a color")
	}
	def(&o.Invalid, "Use #RGB, #RRGGBB or #RRGGBBAA")
	col := follow(value)
	synced := col.Peek()
	text := ui.NewSignal(hexOf(synced))
	show := func(v, _ s.Color) {
		if v != synced {
			synced = v
			text.Set(hexOf(v))
		}
	}
	ui.Watch(col.Get, show)
	root := ui.Row().BaseStyle(fieldsBase).Style(start)
	return root.Children(func() {
		swatch(col.Get, fieldChip)
		ui.Field(label, func() {
			ui.TextInput(text).OnChange(func() {
				next, ok := parseHex(text.Peek())
				if !ok || next == col.Peek() {
					return
				}
				synced = next
				value.Set(next)
				root.SetChanged()
				// The caller may have refused it.
				show(col.Peek(), next)
				sound.Play(sound.Tick)
				kit.Log("HexField", "changed")
			}).Style(s.Width(kit.Space(36)))
		}).Error(func() string {
			if _, ok := parseHex(text.Get()); !ok {
				return o.Invalid
			}
			return ""
		})
	})
}
