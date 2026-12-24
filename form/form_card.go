package form

import (
	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormCardOptions tune a FormCard.
type FormCardOptions struct {
	// Description, Submit and Cancel are caller copy.
	Description, Submit, Cancel string
}

// FormCard holds titled fields on a card; it rises in.
func FormCard(title string, onSubmit, onCancel func(), o FormCardOptions, content func()) ui.Element {
	if title == "" || content == nil {
		panic("form: FormCard needs a title and content")
	}
	needs("FormCard", "onSubmit", onSubmit)
	needs("FormCard", "onCancel", onCancel)
	def(&o.Submit, "Save")
	def(&o.Cancel, "Cancel")
	return card().Children(func() {
		ui.Column().BaseStyle(s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(kit.Rem(1.25)))
			if o.Description != "" {
				kit.Muted(o.Description)
			}
		})
		stack(formBase).Children(content)
		ui.Box().BaseStyle(rowBase, s.Justify(s.End)).Style(filled).Children(func() {
			button.Ghost(o.Cancel, onCancel)
			button.Solid(o.Submit, onSubmit)
		})
	})
}

// card is a card whose fields rise in.
func card() ui.Element {
	return kit.Arrive(kit.Card().BaseStyle(cardBase).Style(filled), kit.From{Y: 12, Fade: 1}, 0)
}
