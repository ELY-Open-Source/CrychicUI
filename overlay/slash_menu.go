package overlay

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// SlashMenuOptions tune a SlashMenu.
type SlashMenuOptions struct {
	// Empty shows when no command matches.
	Empty string
}

// SlashMenu pops icon commands under the caller's field.
func SlashMenu[Q ui.StringValue](label string, field ui.Element, query Q, list []MenuItem, chosen *ui.Signal[string], open *ui.Signal[bool], o SlashMenuOptions) ui.Element {
	items("SlashMenu", label, list, chosen)
	if open == nil {
		panic("overlay: SlashMenu needs open")
	}
	nonNil("SlashMenu", "field", field)
	nonNil("SlashMenu", "query", query)
	def(&o.Empty, "No matching commands")
	moved(open.Get, "SlashMenu")
	root := ui.Box()
	return root.Children(func() {
		all := commands(list, true)
		f := finding(str(query), open, all)
		f.suggest(field, label, o.Empty, open, func() { root.SetChanged() }, func(id string) {
			chosen.Set(id)
			open.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("SlashMenu", "chose", "index", f.place(all, id))
		})
	})
}
