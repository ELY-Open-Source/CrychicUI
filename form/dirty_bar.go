package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DirtyBarOptions tune a DirtyBar.
type DirtyBarOptions struct {
	// Message, Discard and Save are caller copy.
	Message, Discard, Save string
}

// DirtyBar slides up with Discard and Save while dirty.
func DirtyBar[B ui.BoolValue](dirty B, onDiscard, onSave func(), o DirtyBarOptions) ui.Element {
	needs("DirtyBar", "dirty", dirty)
	needs("DirtyBar", "onDiscard", onDiscard)
	needs("DirtyBar", "onSave", onSave)
	def(&o.Message, "Unsaved changes")
	def(&o.Discard, "Discard")
	def(&o.Save, "Save")
	return ui.Column().Style(filled, s.Overflow(s.Clip)).Children(func() {
		bar(flag(dirty), func() { ui.Text(o.Message).Style(s.FontWeight(500)) }, func() {
			plain(o.Discard, sound.Close, func() {
				kit.Log("DirtyBar", "discard")
				onDiscard()
			})
			kit.OnClick(primary(o.Save), sound.Success, func() {
				kit.Log("DirtyBar", "save")
				onSave()
			})
		})
	})
}
