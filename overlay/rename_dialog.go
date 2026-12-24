package overlay

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// RenameDialogOptions tune a RenameDialog.
type RenameDialogOptions struct {
	Label, Cancel, Save string
	// OnAction runs with "submit", the name set.
	OnAction func(id string)
	// OnClose runs as the user closes it without renaming.
	OnClose func()
}

// RenameDialog edits a name, its stem selected.
func RenameDialog(title string, name *ui.Signal[string], open *ui.Signal[bool], o RenameDialogOptions) {
	if title == "" || name == nil || open == nil {
		panic(fmt.Sprintf("overlay: RenameDialog %q needs a name and open", title))
	}
	def(&o.Label, "Name")
	def(&o.Cancel, "Cancel")
	def(&o.Save, "Rename")
	ask(asking{component: "RenameDialog", title: title, label: o.Label, cancel: o.Cancel, submit: o.Save, rename: true,
		onAction: o.OnAction, onClose: o.OnClose}, name, open)
}
