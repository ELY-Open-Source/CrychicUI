package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// InlineFormOptions tune an InlineForm.
type InlineFormOptions struct {
	// Placeholder and Submit are caller copy.
	Placeholder, Submit string
}

// InlineForm is an input and a submit for non-blank text.
func InlineForm(label string, value *ui.Signal[string], onSend func(), o InlineFormOptions) ui.Element {
	if label == "" || value == nil {
		panic("form: InlineForm needs a label and a value")
	}
	needs(fmt.Sprintf("InlineForm %q", label), "onSend", onSend)
	def(&o.Submit, "Submit")
	root := line()
	return root.Children(func() {
		in := edited(root, ui.TextInput(value).Placeholder(o.Placeholder).Label(label).Style(share))
		submits(o.Submit, sound.Send, in, func() bool { return !blank(value.Get()) }, func() {
			kit.Log("InlineForm", "send", "length", len(value.Peek()))
			onSend()
		})
	})
}
