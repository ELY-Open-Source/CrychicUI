package overlay

import (
	"fmt"

	"github.com/ELY-Open-Source/CrychicUI/button"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DangerDialogOptions tune a DangerDialog.
type DangerDialogOptions struct {
	Cancel, Confirm string
	// OnAction runs with "confirm".
	OnAction func(id string)
	// OnClose runs as the user cancels.
	OnClose func()
}

// DangerDialog confirms a destructive action in the danger color.
func DangerDialog[T, B ui.StringValue](title T, text B, open *ui.Signal[bool], o DangerDialogOptions) {
	if blank(title) || open == nil {
		panic(fmt.Sprintf("overlay: DangerDialog %q needs open", current(title)))
	}
	nonNil("DangerDialog", "text", text)
	def(&o.Cancel, "Cancel")
	def(&o.Confirm, "Delete")
	moved(open.Get, "DangerDialog", sound.Warning)
	dialog(open, o.OnClose, "", 400, func() {
		ui.Box().BaseStyle(atTop, s.Gap(12)).Children(func() {
			mark := ui.Box().BaseStyle(centered, s.Size(40, 40)).Style(round, s.Background(s.Palette.Danger.Alpha(0.12)))
			kit.Arrive(mark, kit.From{Scale: 0.6, Fade: 1}, 0).Children(func() {
				glyph("triangle-alert").Style(s.TextColor(s.Palette.Danger))
			})
			ui.Column().BaseStyle(s.Gap(6)).Style(growing).Children(func() {
				ui.Text(title).Style(bold, s.FontSize(kit.Rem(1.1)))
				kit.Muted(text)
			})
		})
		ui.Box().BaseStyle(atEnd).Style(filled).Children(func() {
			button.Ghost(o.Cancel, closer(open, o.OnClose))
			button.Destructive(o.Confirm, func() {
				open.Set(false)
				kit.Log("DangerDialog", "confirmed")
				tell(o.OnAction, "confirm")
			})
		})
	})
}
