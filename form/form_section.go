package form

import (
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormSectionOptions tune a FormSection.
type FormSectionOptions struct {
	// Description is caller copy under the title.
	Description string
}

// FormSection groups fields under a title; it fades in.
func FormSection(title string, o FormSectionOptions, content func()) ui.Element {
	if title == "" || content == nil {
		panic("form: FormSection needs a title and content")
	}
	return kit.Arrive(stack(s.Gap(12)), kit.From{Fade: 1}, 0).Children(func() {
		ui.Column().BaseStyle(s.Gap(4)).Children(func() {
			ui.Text(title).Style(s.FontWeight(600))
			if o.Description != "" {
				kit.Muted(o.Description)
			}
		})
		stack(formBase).Children(content)
	})
}
