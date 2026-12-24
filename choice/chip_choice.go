package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var chipLook = s.Of(round, s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.Checked(s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)))

// ChipChoice is one choice among pill chips.
func ChipChoice[V ui.ListValue[string]](label string, list V, selected *ui.Signal[string]) ui.Element {
	name := who("ChipChoice", label)
	items := options(name, list)
	oneOf(name+" needs a label and a valid selection", label, items, same, selected)
	return picker(func() {
		kit.Log("ChipChoice", "selected", "index", place(items(), same, selected.Peek()))
	}, func(heard func(ui.Element) ui.Element) {
		ui.For(items, same, func(option string) {
			chip := heard(ui.RadioBase(selected, option)).Label(option).BaseStyle(pill).Style(chipLook)
			kit.Press(chip).Children(func() { ui.Text(option).Style(single) })
		})
	}).Label(label).BaseStyle(wrapped)
}
