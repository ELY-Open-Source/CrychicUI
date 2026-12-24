package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// PromptDialogOptions tune a PromptDialog.
type PromptDialogOptions struct {
	Label, Cancel, Submit string
	// OnAction runs with "submit", the value set.
	OnAction func(id string)
	// OnClose runs as the user closes it without submitting.
	OnClose func()
}

// PromptDialog asks for one line; value changes only on submit.
func PromptDialog(title string, value *ui.Signal[string], open *ui.Signal[bool], o PromptDialogOptions) {
	if title == "" || value == nil || open == nil {
		panic(fmt.Sprintf("overlay: PromptDialog %q needs a value and open", title))
	}
	def(&o.Label, title)
	def(&o.Cancel, "Cancel")
	def(&o.Submit, "Submit")
	ask(asking{component: "PromptDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Submit,
		onAction: o.OnAction, onClose: o.OnClose}, value, open)
}
