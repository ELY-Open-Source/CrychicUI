package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionBarOptions tune an ActionBar.
type ActionBarOptions struct {
	// Save and Cancel are button copy.
	Save, Cancel string
}

// ActionBar scrolls content above a Save bar shown when dirty.
func ActionBar[B ui.BoolValue](dirty B, onSave, onCancel func(), o ActionBarOptions, content func()) ui.Element {
	if content == nil {
		panic("form: ActionBar needs content")
	}
	needs("ActionBar", "dirty", dirty)
	needs("ActionBar", "onSave", onSave)
	needs("ActionBar", "onCancel", onCancel)
	def(&o.Save, "Save")
	def(&o.Cancel, "Cancel")
	return ui.Column().Style(filled, s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
		layout.ScrollArea(content).Style(s.Grow(1), s.MinHeight(0))
		bar(flag(dirty), func() {}, func() {
			plain(o.Cancel, sound.Tap, func() {
				kit.Log("ActionBar", "cancel")
				onCancel()
			})
			kit.OnClick(primary(o.Save), sound.Success, func() {
				kit.Log("ActionBar", "save")
				onSave()
			})
		})
	})
}
