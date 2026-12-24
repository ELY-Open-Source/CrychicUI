package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmDialogOptions tune a ConfirmDialog.
type ConfirmDialogOptions struct {
	Cancel, Confirm string
	// OnAction runs with "confirm".
	OnAction func(id string)
	// OnClose runs as the user cancels.
	OnClose func()
}

// ConfirmDialog asks with a title, text, Cancel and Confirm.
func ConfirmDialog[T, B ui.StringValue](title T, text B, open *ui.Signal[bool], o ConfirmDialogOptions) {
	if blank(title) || open == nil {
		panic(fmt.Sprintf("overlay: ConfirmDialog %q needs open", current(title)))
	}
	nonNil("ConfirmDialog", "text", text)
	def(&o.Cancel, "Cancel")
	def(&o.Confirm, "Confirm")
	moved(open.Get, "ConfirmDialog", sound.Open)
	dialog(open, o.OnClose, "", 400, func() {
		ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
		kit.Muted(text)
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
			button.Ghost(o.Cancel, closer(open, o.OnClose))
			button.Solid(o.Confirm, func() {
				open.Set(false)
				kit.Log("ConfirmDialog", "confirmed")
				tell(o.OnAction, "confirm")
			})
		})
	})
}
