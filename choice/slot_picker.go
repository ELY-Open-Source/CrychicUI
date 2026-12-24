package choice

import (
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	slotBase = s.Of(line, s.Padding(6, 12))
	slotLook = s.Of(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Disabled(s.Background(s.Palette.Background)),
		s.Checked(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.AccentText)))
)

// SlotPicker is time slot chips; taken ones dim.
func SlotPicker[V, U ui.ListValue[string]](label string, slots V, taken U, selected *ui.Signal[string]) ui.Element {
	items := options("SlotPicker", slots)
	gone := closed("SlotPicker taken slot is unknown", items, kit.List[string](taken))
	free("SlotPicker needs a label and an empty or free selection", label, items, gone, selected)
	return picker(func() {
		kit.Log("SlotPicker", "selected", "index", place(items(), same, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, same, func(slot string) {
			busy := func() bool { return slices.Contains(gone(), slot) }
			b := heard(ui.RadioBase(selected, slot)).Label(slot).Disabled(busy).BaseStyle(slotBase).Style(slotLook, s.Radius(kit.Radius(1)))
			kit.Press(b).Children(func() { ui.Text(slot).Style(s.FontFeatures("tnum"), s.Strikethrough(busy)) })
		})
	}).Label(label).BaseStyle(wrapped)
}
