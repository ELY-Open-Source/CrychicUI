package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContextMenu opens a styled menu where target is right-clicked.
func ContextMenu(label string, target ui.Element, list []MenuItem, chosen *ui.Signal[string], open *ui.Signal[bool]) ui.Element {
	items("ContextMenu", label, list, chosen)
	if open == nil {
		panic("overlay: ContextMenu needs open")
	}
	nonNil("ContextMenu", "target", target)
	moved(open.Get, "ContextMenu", sound.Open)
	m := ui.ContextMenuBase(target, bound(open, func() { target.SetChanged() }))
	m.Popup(func(panel ui.Element) {
		entries("ContextMenu", m, panel.Label(label), list, chosen)
		panel.Style(s.Origin(0, 0))
	})
	return target
}
