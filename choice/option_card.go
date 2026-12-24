package choice

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OptionCard is a radio card with an animated border.
func OptionCard(title, body, value string, selected *ui.Signal[string]) ui.Element {
	if selected == nil || title == "" {
		panic("choice: " + who("OptionCard", title) + " needs a title and selection")
	}
	root := ui.RadioBase(selected, value).Label(title).Group().BaseStyle(cardBase).Style(cardLook, s.Radius(kit.Radius(1)))
	root.Children(func() {
		dot(func() bool { return selected.Get() == value })
		cardCopy(title, body, bold)
	})
	return edited(root, sound.Select, func() { kit.Log("OptionCard", "selected") })
}
