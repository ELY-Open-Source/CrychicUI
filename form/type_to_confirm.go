package form

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeToConfirmOptions tune a TypeToConfirm.
type TypeToConfirmOptions struct {
	// Prompt formats the name in; Action labels the button.
	Prompt, Action string
}

// TypeToConfirm enables a destructive action once name is typed exactly.
func TypeToConfirm(name string, typed *ui.Signal[string], onConfirm func(), o TypeToConfirmOptions) ui.Element {
	if name == "" || typed == nil {
		panic("form: TypeToConfirm needs a name and a value")
	}
	needs(fmt.Sprintf("TypeToConfirm %q", name), "onConfirm", onConfirm)
	def(&o.Prompt, "Type %s to confirm.")
	def(&o.Action, "Delete")
	prompt, same := fmt.Sprintf(o.Prompt, name), func() bool { return typed.Get() == name }
	root := stack(s.Gap(12))
	return root.Children(func() {
		ui.Text(prompt)
		in := edited(root, ui.TextInput(typed).Label(prompt).Style(filled))
		var confirm ui.Element
		confirm = button.Destructive(o.Action, func() {
			kit.Log("TypeToConfirm", "confirmed")
			onConfirm()
			handOn(confirm, in, same)
		}).Disabled(func() bool { return !same() })
	})
}
