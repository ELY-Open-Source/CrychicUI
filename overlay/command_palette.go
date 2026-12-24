package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// CommandPaletteOptions tune a CommandPalette.
type CommandPaletteOptions struct {
	// Empty shows when no command matches.
	Empty string
	// OnAction runs with the ID of the command chosen.
	OnAction func(id string)
	// OnClose runs as the user closes it without choosing.
	OnClose func()
}

// CommandPalette opens on Cmd+K and filters commands as typed.
func CommandPalette(label string, list []MenuItem, chosen *ui.Signal[string], open *ui.Signal[bool], o CommandPaletteOptions) {
	items("CommandPalette", label, list, chosen)
	if open == nil {
		panic("overlay: CommandPalette needs open")
	}
	def(&o.Empty, "No matching commands")
	query := cleared(open)
	f := finding(query.Get, open, commands(list, false))
	choose := func(id string) {
		chosen.Set(id)
		open.Set(false)
		sound.Play(sound.Select)
		kit.Log("CommandPalette", "chose")
		tell(o.OnAction, id)
	}
	ui.Shortcut(ui.Cmd, ui.KeyK, func() { open.Set(true) })
	moved(open.Get, "CommandPalette", sound.Open)
	dialog(open, o.OnClose, label, 480, func() {
		field := ui.SearchField(query).Label(label).Style(filled).AutoFocus()
		f.keys(field, open.Peek, choose)
		ignoreHeld(field)
		f.results(label, o.Empty, choose)
	})
}
